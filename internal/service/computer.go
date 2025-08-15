package service

import (
	"fmt"

	"github.com/derWhity/inventory-example/internal/logUtil"
	"github.com/derWhity/inventory-example/internal/models"
	"github.com/derWhity/inventory-example/internal/repo"
	"github.com/sirupsen/logrus"
)

func NewComputerService(repo repo.Repo, assignmentLimit uint, notificationSvc Notification) Computer {
	return &computerImpl{
		repo:            repo,
		assignmentLimit: assignmentLimit,
		notificationSvc: notificationSvc,
	}
}

type computerImpl struct {
	repo            repo.Repo
	assignmentLimit uint // Number of computers a single employee can have assigned until a notification is sent
	notificationSvc Notification
}

// notifyIfLimitExceeded sends out a notification to the notification webhook it the limit of computers assigned to
// the given employee is exceeded
//
// This function logs any errors for now. A later implementation might also handle errors more graceful.
func (impl *computerImpl) notifyIfLimitExceeded(employeeAbbreviation string) {
	logger := logrus.WithField(logUtil.FldCategory, "limitCheck")
	if employeeAbbreviation == "" {
		// We do not need to notify anybody about unassigned computers
		return
	}
	num, err := impl.repo.GetNumAssignedComputers(employeeAbbreviation)
	if err != nil {
		logger.WithError(err).
			Error("Failed to get number of assigned computers")
		return
	}
	if num > impl.assignmentLimit {
		if err := impl.notificationSvc.Send(
			"warning",
			employeeAbbreviation,
			fmt.Sprintf(
				"Employee %s has exceeded the limit of assigned computers: %d computers assigned out of %d allowed",
				employeeAbbreviation,
				num,
				impl.assignmentLimit,
			),
		); err != nil {
			logger.WithError(err).
				Error("Failed to send limit exceeded notification")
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
