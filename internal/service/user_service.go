package service


import (
	"time"

	"user-api/internal/models"
)



func CalculateAge(dob time.Time) int {


	now := time.Now()


	age := now.Year() - dob.Year()


	if now.YearDay() < dob.YearDay() {

		age--

	}


	return age

}



func ConvertUser(
	id int32,
	name string,
	dob time.Time,

) models.User {


	return models.User{

		ID:int(id),

		Name:name,

		DOB:dob,

		Age:CalculateAge(dob),

	}

}
