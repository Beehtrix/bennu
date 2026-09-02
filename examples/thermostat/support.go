// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package main

import "net/http"

func getHouseReading(house string) int {
	switch house {
	case "mine":
		return 21
	default:
		return 10
	}
}

func readSession(r *http.Request) (map[string]string, error) {
	return map[string]string{"user": "101"}, nil
}

func getUserReading(userID string) int {
	switch userID {
	case "101":
			return 21
	default:
			return 10
	}
}

func getUserHouseReading(userID, house string) int {
	if userID == "101" && house == "mine" {
		return 21
	}
	return 10
}
