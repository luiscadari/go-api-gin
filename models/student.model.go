package models

import (
	"gopkg.in/validator.v2"
	"gorm.io/gorm"
)

type Student struct {
	gorm.Model
	Name string `json:"name" validate:"nonzero"`
	CPF  string `json:"cpf" validate:"nonzero,min=11,max=11,regexp=^[0-9]*$"`
}

var Students []Student

func Validate(student *Student) error {
	if err := validator.Validate(student); err != nil {
		return err
	}
	return nil;
}