package authorizer

import "time"

type (
	Environment struct {
		ReferenceDate time.Time
	}
)

func (e *Environment) IsWindowOpen(rule string) bool {
	isBusinessDay := e.ReferenceDate.Weekday() != time.Saturday &&
		e.ReferenceDate.Weekday() != time.Sunday

	isBusinessHour := e.ReferenceDate.Hour() >= 9 &&
		e.ReferenceDate.Hour() < 18

	switch rule {
	case "business-hours":
		return isBusinessDay && isBusinessHour
	case "business-days":
		return isBusinessDay
	case "am":
		return e.ReferenceDate.Hour() < 12
	case "pm":
		return e.ReferenceDate.Hour() >= 12
	default:
		return false
	}
}
