package loan

const MaxDays = 30

func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "period cannot be negative"
	}
	if days == 0 {
		return false, "priod must be at least 1 day"
	}
	if days > MaxDays {
		return false, "period is longer than 30 days"
	}
	return true, "ok"
}

















// 1
func ValidateRating(r float64) (bool, string) {
	if r < 0 {
		return false, "valid cant be less than 0"
	}
	if r > 5 {
		return false, "valid cant be more than 5"
	}
	return true, "ok"
}










//2
import (
	"errors"
	"fmt"
)

func Discount(age int) (int, error) {
	if age < 0 {
		return 0, errors.New("age cant be negative")
	}
	if age < 18 {
		return 50, nil
	}
	if age <=64 {
		return 0, nil
	}
	return 30, nil
}

//3
//start 2 1 0
