package functions

import (
	"net/http"
)

// ClientOptions holds configuration for the functions client
type ClientOptions struct {
	HTTPClient *http.Client
	Headers    map[string]string
	Region     string
}

// InvokeOptions contains options for function invocation
type InvokeOptions struct {
	Headers map[string]string
	Method  string // "POST", "GET", etc.
	Body    interface{}
	Region  string
	Timeout int // in milliseconds
}

// FunctionResponse represents the response from a function invocation
type FunctionResponse struct {
	Data       interface{}     `json:"data,omitempty"`
	Error      *FunctionsError `json:"error,omitempty"`
	StatusCode int             `json:"status_code"`
}

// FunctionsError represents a functions error
type FunctionsError struct {
	Message string      `json:"message"`
	Context interface{} `json:"context,omitempty"`
}

func (e *FunctionsError) Error() string {
	return e.Message
}

// FunctionRegion represents available function regions
type FunctionRegion string

const (
	FunctionRegionAny      FunctionRegion = "any"
	FunctionRegionUSEast1  FunctionRegion = "us-east-1"
	FunctionRegionUSWest1  FunctionRegion = "us-west-1"
	FunctionRegionEUWest1  FunctionRegion = "eu-west-1"
	FunctionRegionAPSouth1 FunctionRegion = "ap-south-1"
)
