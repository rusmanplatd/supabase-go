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

// FunctionsResponse represents the response from a function invocation
// Matches the response structure from supabase-js
type FunctionsResponse struct {
	Data     interface{}
	Error    error
	Response *http.Response
}

// FunctionsError is the base error type for Supabase Edge Function invocations
type FunctionsError struct {
	Message string
	Name    string
	Context interface{}
}

func (e *FunctionsError) Error() string {
	return e.Message
}

// FunctionsFetchError is thrown when the network request to an Edge Function fails
type FunctionsFetchError struct {
	FunctionsError
}

// NewFunctionsFetchError creates a new FunctionsFetchError
func NewFunctionsFetchError(context interface{}) *FunctionsFetchError {
	return &FunctionsFetchError{
		FunctionsError: FunctionsError{
			Message: "Failed to send a request to the Edge Function",
			Name:    "FunctionsFetchError",
			Context: context,
		},
	}
}

// FunctionsRelayError is thrown when the Supabase relay cannot reach the Edge Function
type FunctionsRelayError struct {
	FunctionsError
	Response *http.Response
}

// NewFunctionsRelayError creates a new FunctionsRelayError
func NewFunctionsRelayError(response *http.Response) *FunctionsRelayError {
	return &FunctionsRelayError{
		FunctionsError: FunctionsError{
			Message: "Relay Error invoking the Edge Function",
			Name:    "FunctionsRelayError",
			Context: response,
		},
		Response: response,
	}
}

// FunctionsHttpError is thrown when the Edge Function returns a non-2xx status code
type FunctionsHttpError struct {
	FunctionsError
	Response *http.Response
}

// NewFunctionsHttpError creates a new FunctionsHttpError
func NewFunctionsHttpError(response *http.Response) *FunctionsHttpError {
	return &FunctionsHttpError{
		FunctionsError: FunctionsError{
			Message: "Edge Function returned a non-2xx status code",
			Name:    "FunctionsHttpError",
			Context: response,
		},
		Response: response,
	}
}

// FunctionRegion represents available function regions
type FunctionRegion string

// All available function regions matching supabase-js
const (
	FunctionRegionAny          FunctionRegion = "any"
	FunctionRegionApNortheast1 FunctionRegion = "ap-northeast-1"
	FunctionRegionApNortheast2 FunctionRegion = "ap-northeast-2"
	FunctionRegionApSouth1     FunctionRegion = "ap-south-1"
	FunctionRegionApSoutheast1 FunctionRegion = "ap-southeast-1"
	FunctionRegionApSoutheast2 FunctionRegion = "ap-southeast-2"
	FunctionRegionCaCentral1   FunctionRegion = "ca-central-1"
	FunctionRegionEuCentral1   FunctionRegion = "eu-central-1"
	FunctionRegionEuWest1      FunctionRegion = "eu-west-1"
	FunctionRegionEuWest2      FunctionRegion = "eu-west-2"
	FunctionRegionEuWest3      FunctionRegion = "eu-west-3"
	FunctionRegionSaEast1      FunctionRegion = "sa-east-1"
	FunctionRegionUsEast1      FunctionRegion = "us-east-1"
	FunctionRegionUsWest1      FunctionRegion = "us-west-1"
	FunctionRegionUsWest2      FunctionRegion = "us-west-2"
)

// Deprecated: Use FunctionsResponse instead
// FunctionResponse is kept for backward compatibility
type FunctionResponse = FunctionsResponse
