package labs

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strings"

	"charm.land/fantasy"
)

const statusOverloaded = 529

type providerReport struct {
	Code    any    `json:"code"`
	Message string `json:"message"`
}

// DescribeFailure is what to tell the user. The error itself may hold the API key, so don't log or show it.
func (lab Lab) DescribeFailure(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "The request took too long. Try a simpler one."
	}

	failure, ok := errors.AsType[*fantasy.ProviderError](err)
	if !ok {
		return "The AI provider couldn't be reached."
	}

	if errors.Is(failure, io.ErrUnexpectedEOF) {
		return "The AI provider's reply was cut off. Try again."
	}

	report := reportIn(failure.ResponseBody)
	message := strings.ToLower(report.Message + " " + failure.Message)

	switch {
	case failure.StatusCode == http.StatusPaymentRequired,
		report.Code == "insufficient_quota",
		failure.ErrorType == "insufficient_quota",
		strings.Contains(message, "credit balance"),
		strings.Contains(message, "insufficient balance"):
		return "The AI provider account is out of credit."
	case failure.StatusCode == http.StatusUnauthorized,
		failure.StatusCode == http.StatusForbidden,
		strings.Contains(message, "api key not valid"):
		return "The AI provider rejected the API key."
	case failure.StatusCode == http.StatusTooManyRequests,
		failure.StatusCode == http.StatusServiceUnavailable,
		failure.StatusCode == statusOverloaded,
		failure.TransientError:
		return "The AI provider is busy. Try again in a moment."
	case report.Message == "":
		return "The AI provider couldn't answer."
	}

	return strings.ReplaceAll(report.Message, lab.apiKey, "[API key]")
}

// reportIn reads the error in a response, which may come with its status line and headers, and in chunks.
func reportIn(response []byte) providerReport {
	body := string(response)
	if strings.HasPrefix(body, "HTTP/") {
		_, body, _ = strings.Cut(body, "\r\n\r\n")
	}

	start := strings.IndexByte(body, '{')
	if start < 0 {
		return providerReport{}
	}

	var envelope struct {
		Error *providerReport `json:"error"`
		providerReport
	}
	if err := json.UnmarshalDecode(jsontext.NewDecoder(strings.NewReader(body[start:])), &envelope); err != nil {
		return providerReport{}
	}

	if envelope.Error != nil {
		return *envelope.Error
	}

	return envelope.providerReport
}
