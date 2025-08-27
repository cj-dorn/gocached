package consts

import "fmt"

const SERVER_ERROR string = "SERVER_ERROR\r\n"
const CLIENT_SUCCESS string = "SUCCESS\r\n"
const ALREADY_STORED string = "ALREADY STORED\r\n"
const STORED string = "STORED\r\n"
const NOT_STORED string = "NOT_STORED\r\n"

func CreateResponseMessage(messageType string, msg string) string {
	return fmt.Sprintf("%s %s\r\n", messageType, msg)
}

func MakeValueResponse(value string) string {
	return fmt.Sprintf("VALUE %s\r\n", value)
}

const ADD_TYPE string = "ADD"
const SET_TYPE string = "SET"
const GET_TYPE string = "GET"
const DELETE_TYPE string = "DELETE"
const INC_TYPE string = "INCR"
