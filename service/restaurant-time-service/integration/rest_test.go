package integration

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/internal/app"
)

func TestSmokeMain(t *testing.T) {
	appShutdownCh := make(chan struct{}, 1)
	port := reserveTCPPort(t)
	t.Setenv("PORT", strconv.Itoa(port))
	host := hostFromPort(port)

	logger := logging.GetLoggerFromEnv("test-app")
	ctx, cancelCtxFn := context.WithCancel(context.Background())
	defer cancelCtxFn()

	testClient, cancelFn := setupTestClient(ctx, t, host)
	defer cancelFn()
	go func() {
		assert.NoError(t, app.SetupAndRun(ctx, logger, app.NewContext(), cancelCtxFn))
		cancelCtxFn()
		appShutdownCh <- struct{}{}
	}()

	// Smoke test
	waitForLive(ctx, host+"/status")
	assertHTTPGetOk(t, testClient, "/status")
	assertHTTPGetOk(t, testClient, "/api-docs")
	assertHTTPGetOk(t, testClient, "/application/prometheus")

	assertHTTPPostOk(t, testClient, "/api/v1/resolve-opening-time", "{}")
	assertHTTPMethodHasContentType(t, testClient, "POST", "/api/v1/resolve-opening-time", "{}", "text/plain; charset=utf-8")
	cancelCtxFn()
	<-appShutdownCh
}

func TestPostResolveOpeningTimeV1(t *testing.T) {
	appShutdownCh := make(chan struct{}, 1)
	port := reserveTCPPort(t)
	t.Setenv("PORT", strconv.Itoa(port))
	host := hostFromPort(port)

	logger := logging.GetLoggerFromEnv("test-app")
	ctx, cancelCtxFn := context.WithCancel(context.Background())
	defer cancelCtxFn()

	testClient, cancelFn := setupTestClient(ctx, t, host)
	defer cancelFn()
	go func() {
		assert.NoError(t, app.SetupAndRun(ctx, logger, app.NewContext(), cancelCtxFn))
		cancelCtxFn()
		appShutdownCh <- struct{}{}
	}()

	testCases := []struct {
		name           string
		payload        string
		expectResponse string
	}{
		{
			"empty body",
			"{}",
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: Closed",
		},
		{
			"example1",
			`{"monday":[{"type":"open","value":32400},{"type":"close","value":72000}],"tuesday":[],"friday":[{"type":"open","value":64800}],"saturday":[{"type":"close","value":3600},{"type":"open","value":32400},{"type":"close","value":39600},{"type":"open","value":57600},{"type":"close","value":82800}]}`,
			"Monday: 9 AM - 8 PM\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: 6 PM - 1 AM\nSaturday: 9 AM - 11 AM, 4 PM - 11 PM\nSunday: Closed",
		},
		{
			"example2",
			`{"monday":[],"tuesday":[{"type":"open","value":36000},{"type":"close","value":64800}],"wednesday":[],"thursday":[{"type":"open","value":37800},{"type":"close","value":64800}],"friday":[{"type":"open","value":36000}],"saturday":[{"type":"close","value":3600},{"type":"open","value":36000}],"sunday":[{"type":"close","value":3600},{"type":"open","value":43200},{"type":"close","value":75600}]}`,
			"Monday: Closed\nTuesday: 10 AM - 6 PM\nWednesday: Closed\nThursday: 10:30 AM - 6 PM\nFriday: 10 AM - 1 AM\nSaturday: 10 AM - 1 AM\nSunday: 12 PM - 9 PM",
		},
		{
			"time span over sunday midnight",
			`{"monday":[{"type":"close","value":7200}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 2 AM",
		},
		{
			"time close at midnight",
			`{"sunday":[{"type":"open","value":36000}, {"type":"close","value":86399}]}`,
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 12 AM",
		},
		{
			"time span over sunday midnight with the same time",
			`{"monday":[{"type":"close","value":36000}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 10 AM (next day)",
		},
		{
			"time span over sunday midnight and until exact noon",
			`{"monday":[{"type":"close","value":43200}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closes at 12 PM\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: Opens at 10 AM",
		},
		{
			"time span over sunday midnight and just before noon",
			`{"monday":[{"type":"close","value":43140}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 11:59 AM (next day)",
		},
		{
			"time span over sunday midnight and just 20 seconds after",
			`{"monday":[{"type":"close","value":20}],"sunday":[{"type":"open","value":36000}]}`,
			// Even though 10 AM - 12 AM does not mean 2 hours but 10 AM - 12 PM - 12 AM, so 14 hours, I think I will assume that 12 AM should be interpreted as midnight
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 12 AM",
		},
		{
			"time span total 1 day",
			`{"sunday":[{"type":"open","value":0},{"type":"close","value":86399}]}`,
			"Monday: Closed\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 12 AM - 12 AM (next day)",
		},
		{
			"time span over sunday midnight and monday noon",
			`{"monday":[{"type":"close","value":64800}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closes at 6 PM\nTuesday: Closed\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: Opens at 10 AM",
		},
		{
			"time span over sunday midnight and some other night",
			`{"monday":[{"type":"close","value":7200}],"tuesday":[{"type":"open","value":61200}],"wednesday":[{"type":"close","value":25200}],"sunday":[{"type":"open","value":36000}]}`,
			"Monday: Closed\nTuesday: 5 PM - 7 AM\nWednesday: Closed\nThursday: Closed\nFriday: Closed\nSaturday: Closed\nSunday: 10 AM - 2 AM",
		},
		{
			"time span over serveral days",
			`{"monday":[{"type":"close","value":7200}],"thursday":[{"type":"open","value":36000}]}`,
			"Monday: Closes at 2 AM\nTuesday: Closed\nWednesday: Closed\nThursday: Opens at 10 AM\nFriday: Open all day\nSaturday: Open all day\nSunday: Open all day",
		},

		//Error cases
		{
			"wrong number of open and close events: 3 events",
			`{"monday":[{"type":"close","value":7200}],"thursday":[{"type":"open","value":36000}],"friday":[{"type":"open","value":36000}]}`,
			"{\"error\":\"inconsistent event during the week\",\"message\":\"failed to resolve input\"}",
		},
		{
			"wrong order of open close events",
			`{"monday":[{"type":"open","value":32400},{"type":"open","value":72000}]}`,
			"{\"error\":\"event pair is not valid during the week\",\"message\":\"failed to resolve input\"}",
		},
		{
			"duplicate events",
			`{"monday":[{"type":"open","value":32400},{"type":"close","value":32400}]}`,
			"{\"error\":\"failed interpreting Monday with error: duplicated event found with : 32400\",\"message\":\"failed to resolve input\"}",
		},
		{
			"invalid unix time",
			`{"monday":[{"type":"open","value":32400},{"type":"close","value":90000}]}`,
			"{\"error\":\"failed in validating input in Monday: invalid UNIX value : 90000\",\"message\":\"failed to resolve input\"}",
		},
		{
			"incomplete json",
			`{"monday":[{"type":"open","value":32400},{"ty}`,
			"{\"error\":\"unexpected EOF\",\"message\":\"failed to decode request body\"}",
		},
	}
	waitForLive(ctx, host+"/status")

	for _, tr := range testCases {
		t.Run("test "+tr.name, func(t *testing.T) {
			assertHTTPMethodResponse(t, testClient, "POST", "/api/v1/resolve-opening-time",
				tr.payload,
				tr.expectResponse)
		})
	}
	cancelCtxFn()
	<-appShutdownCh
}

func assertHTTPGetOk(t *testing.T, cl testClient, url string) {
	assertHTTPMethodOk(t, cl, "GET", url, "")
}
func assertHTTPPostOk(t *testing.T, cl testClient, url string, data string) {
	assertHTTPMethodOk(t, cl, "POST", url, data)
}
func assertHTTPMethodOk(t *testing.T, cl testClient, method, url, data string) {
	assertHTTPMethodStatus(t, cl, method, url, data, http.StatusOK)
}
func assertHTTPMethodStatus(t *testing.T, cl testClient, method, url, data string, expectedStatus int) {
	resp := cl(method, url, data)
	msg := ""
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		assert.NoError(t, err)
		msg = string(body)
	}
	assert.Equal(t, expectedStatus, resp.StatusCode, msg)
}

func assertHTTPMethodHasContentType(t *testing.T, cl testClient, method, url, data, expectedContentType string) {
	resp := cl(method, url, data)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	assert.Equal(t, expectedContentType, resp.Header.Get("Content-Type"), "Unexpected content type")
}

func assertHTTPMethodResponse(t *testing.T, cl testClient, method, url, data string, expectedresponse string) {
	resp := cl(method, url, data)
	var body string
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		assert.NoError(t, err)
		body = string(data)
	}
	assert.Equal(t, expectedresponse, body, "Not equal response content")
}
