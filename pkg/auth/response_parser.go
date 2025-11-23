package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// parseAPIResponse parses an API response and handles various error types
func parseAPIResponse(data []byte, statusCode int) ([]byte, error) {
	var response map[string]interface{}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	// Check for weak password errors
	if errorCode, ok := response["error_code"].(string); ok && errorCode == "weak_password" {
		return parseWeakPasswordError(response, statusCode)
	}

	// Legacy weak password detection
	if weakPassword, ok := response["weak_password"].(map[string]interface{}); ok {
		return parseWeakPasswordLegacy(weakPassword, statusCode)
	}

	// Check for other specific error codes
	if errorCode, ok := response["error_code"].(string); ok {
		return handleErrorCode(response, errorCode, statusCode)
	}

	// No specific error detected, return original response
	return data, nil
}

// parseWeakPasswordError handles modern weak password errors with error codes
func parseWeakPasswordError(response map[string]interface{}, statusCode int) ([]byte, error) {
	weakPasswordData, ok := response["weak_password"].(map[string]interface{})
	if !ok {
		weakPasswordData = make(map[string]interface{})
	}

	reasons := []WeakPasswordReason{}
	if reasonsInterface, ok := weakPasswordData["reasons"].([]interface{}); ok {
		for _, reason := range reasonsInterface {
			if reasonStr, ok := reason.(string); ok {
				switch reasonStr {
				case "length":
					reasons = append(reasons, WeakPasswordReasonLength)
				case "characters":
					reasons = append(reasons, WeakPasswordReasonCharacters)
				case "pwned":
					reasons = append(reasons, WeakPasswordReasonPwned)
				}
			}
		}
	}

	message := "Password is considered weak"
	if msg, ok := weakPasswordData["message"].(string); ok {
		message = msg
	} else if msg, ok := response["msg"].(string); ok {
		message = msg
	}

	weakPassword := &WeakPassword{
		Reasons: reasons,
		Message: message,
	}

	// Return the response with weak password information preserved
	response["weak_password"] = weakPassword
	return json.Marshal(response)
}

// parseWeakPasswordLegacy handles legacy weak password detection
func parseWeakPasswordLegacy(weakPassword map[string]interface{}, statusCode int) ([]byte, error) {
	reasons := []WeakPasswordReason{}
	if reasonsInterface, ok := weakPassword["reasons"].([]interface{}); ok {
		for _, reason := range reasonsInterface {
			if reasonStr, ok := reason.(string); ok {
				switch reasonStr {
				case "length":
					reasons = append(reasons, WeakPasswordReasonLength)
				case "characters":
					reasons = append(reasons, WeakPasswordReasonCharacters)
				case "pwned":
					reasons = append(reasons, WeakPasswordReasonPwned)
				}
			}
		}
	}

	message := "Password is considered weak"
	if msg, ok := weakPassword["message"].(string); ok {
		message = msg
	}

	weakPasswordObj := &WeakPassword{
		Reasons: reasons,
		Message: message,
	}

	// Create new response with properly typed weak password
	response := map[string]interface{}{
		"weak_password": weakPasswordObj,
	}
	return json.Marshal(response)
}

// handleErrorCode handles various error codes from the API
func handleErrorCode(response map[string]interface{}, errorCode string, statusCode int) ([]byte, error) {
	switch errorCode {
	case "email_not_confirmed":
		return nil, NewAuthEmailNotConfirmedError()
	case "phone_not_verified":
		return nil, NewAuthPhoneNotVerifiedError()
	case "over_request_rate_limit":
		message := "Rate limit exceeded"
		if msg, ok := response["msg"].(string); ok {
			message = msg
		}
		return nil, NewAuthRateLimitExceededError(message)
	case "over_email_send_rate_limit":
		message := "Email send rate limit exceeded"
		if msg, ok := response["msg"].(string); ok {
			message = msg
		}
		return nil, NewAuthRateLimitExceededError(message)
	case "over_sms_send_rate_limit":
		message := "SMS send rate limit exceeded"
		if msg, ok := response["msg"].(string); ok {
			message = msg
		}
		return nil, NewAuthRateLimitExceededError(message)
	case "bad_code_verifier":
		message := "Invalid code verifier"
		if msg, ok := response["msg"].(string); ok {
			message = msg
		}
		return nil, NewAuthPKCEError(message, "bad_code_verifier")
	case "session_not_found":
		return nil, ErrSessionNotFound
	case "invalid_token":
		return nil, ErrInvalidToken
	default:
		// For other error codes, return a generic AuthError
		message := "Authentication error"
		if msg, ok := response["msg"].(string); ok {
			message = msg
		}
		return nil, &AuthError{
			Message:    message,
			StatusCode: statusCode,
			Code:       errorCode,
		}
	}
}

// IsRetryableStatusCode checks if a status code indicates a retryable error
func IsRetryableStatusCode(statusCode int) bool {
	return statusCode >= 500 && statusCode < 600 || statusCode == http.StatusRequestTimeout || statusCode == http.StatusTooManyRequests
}

// ExtractWeakPasswordFromResponse extracts weak password information from a response
func ExtractWeakPasswordFromResponse(data []byte) (*WeakPassword, error) {
	var response map[string]interface{}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, err
	}

	weakPasswordData, ok := response["weak_password"].(map[string]interface{})
	if !ok {
		return nil, nil
	}

	reasons := []WeakPasswordReason{}
	if reasonsInterface, ok := weakPasswordData["reasons"].([]interface{}); ok {
		for _, reason := range reasonsInterface {
			if reasonStr, ok := reason.(string); ok {
				switch reasonStr {
				case "length":
					reasons = append(reasons, WeakPasswordReasonLength)
				case "characters":
					reasons = append(reasons, WeakPasswordReasonCharacters)
				case "pwned":
					reasons = append(reasons, WeakPasswordReasonPwned)
				}
			}
		}
	}

	message, _ := weakPasswordData["message"].(string)

	return &WeakPassword{
		Reasons: reasons,
		Message: message,
	}, nil
}