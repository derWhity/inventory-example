package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/derWhity/inventory-example/internal/logUtil"
	"github.com/sirupsen/logrus"
)

func NewWebhookNotificationService(notificationWebhookURL string) (Notification, error) {
	if _, err := url.Parse(notificationWebhookURL); err != nil {
		return nil, fmt.Errorf("invalid webhook URL: %w", err)
	}
	return &notificationImpl{url: notificationWebhookURL}, nil
}

type notificationImpl struct {
	url string
}

func (impl *notificationImpl) Send(level, employeeAbbreviation, message string) error {
	logger := logrus.
		WithField(logUtil.FldCategory, "notify").
		WithField(logUtil.FldEmployee, employeeAbbreviation)

	// Normally, the payload would have its own type
	payload := map[string]string{
		"level":                level,
		"employeeAbbreviation": employeeAbbreviation,
		"message":              message,
	}
	// Since the payload is so small, this is safe to do in-memory.
	// For larger payloads, using json.NewEncoder() might save some resources
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("could not marshal payload: %w", err)
	}
	logger = logger.WithField(logUtil.FldURL, impl.url)
	response, err := http.Post(impl.url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("could not send notification: %w", err)
	}
	// Not sure which code the notification service responds with so assuming that everything 200ish is okay
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var data []byte
		var err error
		// Potential DOS-potential in this case when large responses are returned
		// A more sophisticated client should handle this differently - for this example, I deem it okay for now for
		// debugging reasons
		if response.Header.Get("Content-Type") == "application/json" {
			data, err = io.ReadAll(response.Body)
			if err != nil {
				logger.WithError(err).Warn("Failed to read response body")
			}
			defer response.Body.Close()
		}
		return fmt.Errorf("notification service returned an error: status code: %d, payload: %s", response.StatusCode, string(data))
	}
	return nil
}
