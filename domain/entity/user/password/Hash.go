package passwordEntity

import (
	"example_project/infrastructure/errors"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost int = 10

type Hash string

func NewHash(plainTextPassword string) (Hash, error) {
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(plainTextPassword), bcryptCost)
	if err != nil {
		return "", err
	}

	return Hash(hashBytes), nil
}

func HashFrom(hashStr string) (Hash, error) {
	if hashStr == "" {
		return "", ErrHashIsEmpty
	}

	return Hash(hashStr), nil
}

func (h Hash) String() string {
	return string(h)
}

func (h Hash) ComparePassword(plainTextPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(h), []byte(plainTextPassword))
	if err != nil {
		return wrapBcryptError(err)
	}

	return nil
}

func wrapBcryptError(err error) error {
	if err == bcrypt.ErrMismatchedHashAndPassword {
		return ErrMismatchedPassword
	}

	return errors.NewError(ComparePasswordUnknownErrorCode, err.Error())
}
