# About the repo:

- prerequisite: `go >= 1.21.4`, `make`
- `./pkg` is where standard share libraries for enable server developments
- `./service/*` is where services can be located
- each service needs to specify Open API under `./service/*/openapi.yaml`, the template code is generated under `./service/*/api/`
  `./service/*/api/models.go` specify generated model structs
  `./service/*/api/server.go` specify generated chi-server implementation
  `./service/*/api/spec.go` specify generated swagger specification
  to generate template code, use `make oapi-gen/service/${service-name}` i.e ``make oapi-gen/service/restaurant-time-service` where service-name is the name of the folder that the service is located uner `./service`
- to start a service, run `make start-server/service/${service-name}` i.e `make start-server/service/restaurant-time-service`
- to run tests, run `make run-test`
- why `go mod vendor` folder `vendor` is included with the review: it is a preference and habit culture from my current company that bring development with go along with some benefit, some could be specified under: https://victoriametrics.com/blog/vendoring-go-mod-vendor/

# Analysis

- if the week day field is missing (from "monday" to "sunday"), I would assume it with default "[]" (closed all day)
- For this assignment, I think the hardest thing is to figure out sensible way to display the time that span multiple days, to be able to display the sensible text for human to read, I did following:

1. Typically the business opening in the day get interpreted with the hours that the day started. I think that if the closing time, that last before 12 PM, is more sensible to display as continuous open previous of the next day. When the opening time passed noon, I think separate the period to display is more sensible.
   i.e, Restaurant open from 6 PM Friday until 3PM Saturday:

   Friday: 6 PM - 3 PM
   Saturday: Closed (not okay)

   ==> should be change into
   Friday: Opens at 6 PM
   Saturday: Closes at 3 PM (as this is more sensible as in saturday there is meaningful time of the restaurant open since midnight to 3 PM)

   And this is implemented, the same is done if the time span multiple days:
   i.e Restaurant open from 6 PM Friday until 3PM Sunday:
   
   Friday: Opens at 6 PM
   Saturday: Open all day
   Sunday: Closes at 3 PM

and if restaurant opens on Friday 10 AM, closes at 11 AM Saturday,
as 11 AM is still before noon, I would like to use the rule that I have used, this will be included with Friday
but it is not appropriate to display:
Friday: 10 AM - 11 AM (confusing time)
-> Friday: 10 AM - 11 AM (next day)
the same with
Friday: 10 AM - 10 AM (next day)
but Friday: 10 AM - 9:30 AM
this is some time not okay too, but it is okay for some morning hour i.e 10 AM - 3 AM
At the end, I have only implemented attach (next day) if the time of opening is less than close time as if they are on the same day, so opening 10 < close 11 will include "(next day)"

All the behaviors could be seen under `./service/restaurant-time-service/integration/rest_test.go`

# Part 2: Reflection on data format

- I think that the data format is good enough to interprete the opening hours of restaurant, and this solution is the evidence that the data format still works in most of the case.
- I think the case that we do not cover yet is how to represent a day that opens 24 hours or a week that opens 24/7
  (for now, opening from beginning of the day - end of the day will be indicate as 12 AM - 12 AM (next day))

I think one small improvement could be done:
We would specify the open/close event as in the week without specify the week day, but it is how many seconds it lasted since Monday 12 AM
the reason:

- currently we can represent that opening/closing time for the whole day, i.e 0 - 86400 for monday, currently, with current format, we can only specify 0 - 86399 as second 86400 would falls on Tuesday. With UNIX time that counts second from the beginning of the week, it is possible.
- We could also specify the whole week open as 0 - 604800 as our reference is still under a week, so we are not violating the next week.
- This would save server some logic in flattening opening/closing events during the weeks, and I believe it is even easier to use mathematic operator to exact the weekday from the second (i.e unix-seconds / 86400 will be the order of the week day)
- payload size in this case can vary, but with larger int to specify UNIX second, it seems that the payload would have slightly bigger size.
