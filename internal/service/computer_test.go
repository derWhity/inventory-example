package service_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/derWhity/inventory-example/internal/models"
	repomock "github.com/derWhity/inventory-example/internal/repo/mock"
	"github.com/derWhity/inventory-example/internal/service"
	"github.com/derWhity/inventory-example/internal/service/mock"
	"github.com/stretchr/testify/assert"
)

var notificationTriggerTestCases = []struct {
	desc       string // Just
	limit      uint
	returned   uint
	numUpdated int
	triggered  int
}{
	{"No triggers when limit == computers", 0, 0, 0, 0},
	{"No triggers when limit == computers (+update)", 0, 0, 1, 0},
	{"2 triggers when limit < computers (-update)", 10, 11, 0, 2},
	{"3 triggers when limit < computers (+update)", 10, 11, 1, 3},
}

// TestNotificationTriggers tests if the notification service triggers when the limit is reached
//
// This is an example test case for the use of mocked layer entities
func TestNotificationTriggers(t *testing.T) {
	for _, testCase := range notificationTriggerTestCases {
		notificationSvc := mock.Notification{}
		repo := repomock.Repo{}
		computerSvc := service.NewComputerService(&repo, testCase.limit, &notificationSvc)
		repo.GetComputerByMACReturns(&models.Computer{}, nil)
		repo.GetNumAssignedComputersReturns(testCase.returned, nil)
		repo.AssignComputerReturns(testCase.numUpdated, nil)
		num := notificationSvc.SendCallCount()
		// The three operations that should trigger a notification
		assert.Nil(t,
			computerSvc.Create(&models.Computer{EmployeeAbbreviation: "foo"}),
			fmt.Sprintf("%s (No errors when creating a new computer)", testCase.desc),
		)
		assert.Nil(t,
			computerSvc.AssignToEmployee("aa:bb:cc:dd:ee:ff", "foo"),
			fmt.Sprintf("%s (No errors when assiging to employee)", testCase.desc),
		)
		assert.Nil(t,
			computerSvc.Update("aa:bb:cc:dd:ee:ff", &models.Computer{EmployeeAbbreviation: "foo"}),
			fmt.Sprintf("%s (No errors when updating a computer)", testCase.desc),
		)

		// The rest of the operations which should not trigger a notification
		assert.Nil(t,
			computerSvc.Delete("aa:bb:cc:dd:ee:ff"),
			fmt.Sprintf("%s (No errors when deleting new computer)", testCase.desc),
		)
		_, err := computerSvc.GetByMAC("aa:bb:cc:dd:ee:ff")
		assert.Nil(t, err, fmt.Sprintf("%s (No errors when loading a computer)", testCase.desc))
		_, err = computerSvc.List(nil)
		assert.Nil(t, err, fmt.Sprintf("%s (No errors when listing computers)", testCase.desc))

		// Wait for possible goroutines to finish
		// In a real application an optional wait group would be added to the service instead
		time.Sleep(time.Millisecond * 50)
		// Final check
		assert.Equal(t,
			num+testCase.triggered,
			notificationSvc.SendCallCount(),
			fmt.Sprintf("%s (Number of triggers matches)", testCase.desc),
		)
	}
}
