package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/derWhity/inventory-example/internal/logUtil"
	"github.com/derWhity/inventory-example/internal/models"
	"github.com/derWhity/inventory-example/internal/repo"
	"github.com/sirupsen/logrus"
)

func NewComputerService(repo repo.Repo, notificationWebhookURL string, assignmentLimit int) Computer {
	return &computerImpl{
		repo:            repo,
		assignmentLimit: assignmentLimit,
		webhookURL:      notificationWebhookURL,
	}
}

type computerImpl struct {
	repo            repo.Repo
	assignmentLimit int    // Number of computers a single employee can have assigned until a notification is sent
	webhookURL      string // URL used for the notification
}

// notifyIfLimitExceeded sends out a notification to the notification webhook it the limit of computers assigned to
// the given employee is exceeded
//
// This function logs any errors for now. A later implementation might also handle errors more graceful.
func (impl *computerImpl) notifyIfLimitExceeded(employeeAbbreviation string) {
	if employeeAbbreviation == "" {
		// We do not need to notify anybody about unassigned computers
		return
	}
	logger := logrus.
		WithField(logUtil.FldCategory, "notify").
		WithField(logUtil.FldEmployee, employeeAbbreviation)
	num, err := impl.repo.GetNumAssignedComputers(employeeAbbreviation)
	if err != nil {
		logger.
			WithError(err).
			Warn("Failed to get number of assigned computers")
		return
	}
	if num > impl.assignmentLimit {
		// Simple solution.
		// Normally, the payload would have its own type
		payload := map[string]string{
			"level":                "warning",
			"employeeAbbreviation": employeeAbbreviation,
			"message": fmt.Sprintf(
				"Employee %s has exceeded the limit of assigned computers: %d computers assigned out of %d allowed",
				employeeAbbreviation,
				num,
				impl.assignmentLimit,
			),
		}
		// Since the payload is so small, this is safe to do in-memory.
		// For larger payloads, using json.NewEncoder() might save some resources
		data, err := json.Marshal(payload)
		if err != nil {
			logger.
				WithError(err).
				Warn("Failed to marshal JSON payload for notification")
			return
		}
		logger = logger.WithField(logUtil.FldURL, impl.webhookURL)
		response, err := http.Post(impl.webhookURL, "application/json", bytes.NewReader(data))
		if err != nil {
			logger.
				WithError(err).
				Warn("Failed to send notification to webhook")
			return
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
			if len(data) > 0 {
				logger = logger.WithField(logUtil.FldResponse, string(data))
			}
			logger.Warn("Failed to send notification to webhook")
		}
	}
}

func (impl *computerImpl) Create(newComputerData *models.Computer) error {
	if newComputerData == nil {
		return fmt.Errorf("no computer data provided")
	}
	// Normally, the business logic here would do validations. Due to the limited use-case it is safe to let Gin inside
	// the transport do those and trust what arrives here.
	if err := impl.repo.CreateComputer(newComputerData); err != nil {
		return err
	}
	go impl.notifyIfLimitExceeded(newComputerData.EmployeeAbbreviation)
	return nil
}

func (impl *computerImpl) GetByMAC(macAddress models.MacAddress) (*models.Computer, error) {
	return impl.repo.GetComputerByMAC(macAddress)
}

func (impl *computerImpl) List(employeeAbbreviation *string) ([]*models.Computer, error) {
	return impl.repo.ListComputers(employeeAbbreviation)
}

func (impl *computerImpl) Update(macAddress models.MacAddress, newComputerData *models.Computer) error {
	if newComputerData == nil {
		return fmt.Errorf("no computer data provided")
	}
	// Could be solved with fewer queries executed, but kept for the sake of simplicity
	oldComputer, err := impl.GetByMAC(macAddress)
	if err != nil {
		return err
	}
	if oldComputer == nil {
		return repo.ErrNotExist
	}
	err = impl.repo.UpdateComputer(macAddress, newComputerData)
	if err != nil {
		return err
	}
	if newComputerData.EmployeeAbbreviation != "" &&
		oldComputer.EmployeeAbbreviation != newComputerData.EmployeeAbbreviation {
		go impl.notifyIfLimitExceeded(newComputerData.EmployeeAbbreviation)
	}
	return nil
}

func (impl *computerImpl) Delete(macAddress models.MacAddress) error {
	return impl.repo.DeleteComputer(macAddress)
}

func (impl *computerImpl) AssignToEmployee(macAddress models.MacAddress, employeeAbbreviation string) error {
	oldComputer, err := impl.GetByMAC(macAddress)
	if err != nil {
		return err
	}
	if oldComputer == nil {
		return repo.ErrNotExist
	}
	numChanged, err := impl.repo.AssignComputer(macAddress, employeeAbbreviation)
	if err != nil {
		return err
	}
	if employeeAbbreviation != "" && numChanged > 0 {
		go impl.notifyIfLimitExceeded(employeeAbbreviation)
	}
	return nil
}
