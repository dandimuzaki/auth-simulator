package utils

import (
	"errors"
	"regexp"
	"strings"
)

func ValidateEmail(str string) []error {
	var errList []error
	splitted := strings.Split(str, "@")
	if len(splitted) > 2 || len(splitted) < 2 {
		errList = append(errList, errors.New("email must contain exactly one @ symbol"))
	}
	local := splitted[0]
	domain := splitted[1]
	if string(local[0]) == "." || string(local[len(local)-1]) == "." {
		errList = append(errList, errors.New("local name must not start or end with a dot"))
	}
	localRe := regexp.MustCompile(`[a-zA-Z0-9_.-]`)
	for _, s := range local {
		if !localRe.MatchString(string(s)) {
			errList = append(errList, errors.New("local name can only contain letters (a-z, A-Z), digits (0-9), dots (.), underscores (_), or hyphens (-)"))
			break
		}
	}
	for i:=0; i<len(str)-1; i++ {
		if string(str[i]) == "." {
			if string(str[i+1]) == "." {
				errList = append(errList, errors.New("neither the local or domain part can have two dots in a row"))
				break
			}
		}
	}
	domainRe := regexp.MustCompile(`[a-zA-z]`)
	domainSplitted := strings.Split(domain, ".")
	for _, l := range strings.Split(domainSplitted[len(domainSplitted)-1], "") {
		if !domainRe.MatchString(l) {
			errList = append(errList, errors.New("domain name must end with a dot followed by at least two letters"))
			break
		}
	}
	return errList
}

func ValidatePhoneNumber(str string) []error {
	var errList []error
	if len(str) <10 {
		errList = append(errList, errors.New("phone number must contain minimum 10 digits"))
	}
	if len(str) >15 {
		errList = append(errList, errors.New("phone number must contain maximal 15 digits"))
	}
	mustNumber := regexp.MustCompile(`[0-9]`)
	for _, s := range str {
		if !mustNumber.MatchString(string(s)) {
			errList = append(errList, errors.New("phone number must contain only numbers"))
			break
		}
	}
	return errList
}

func ValidatePassword(str string) []error {
	var errList []error
	if len(str) < 6 {
		errList = append(errList, errors.New("password must be at least 6 characters long"))
	}
	hasSpecial := regexp.MustCompile(`[!@#$%^&*]`)
	if !hasSpecial.MatchString(str) {
		errList = append(errList, errors.New("password must contain special character from this set: !, @, #, $, %, ^, &, or *"))
	}
	hasUpper := regexp.MustCompile(`[A-Z]`)
	if !hasUpper.MatchString(str) {
		errList = append(errList, errors.New("password must contain uppercase letters"))
	}
	hasLower := regexp.MustCompile(`[a-z]`)
	if !hasLower.MatchString(str) {
		errList = append(errList, errors.New("password must contain lowercase letters"))
	}
	hasNumber := regexp.MustCompile(`[0-9]`)
	if !hasNumber.MatchString(str) {
		errList = append(errList, errors.New("password must contain at least one number"))
	}
	return errList
}