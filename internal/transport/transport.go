package transport

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/derWhity/inventory-example/internal/models"
	"github.com/derWhity/inventory-example/internal/repo"
	"github.com/derWhity/inventory-example/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	ginlogrus "github.com/toorop/gin-logrus"
)

var employeeRegex = regexp.MustCompile(`^(?:[a-z]{3})?$`)

// HTTPTransport is the outside interface required for controlling the transport's lifecycle
//
// NOTE:
// For simplicity, we assume a blocking behaviour here, so no other functions are needed for now
type HTTPTransport interface {
	Run(address ...string) error
}

// HTTPTransport is the struct housing the transport and its dependencies
type httpTransportImpl struct {
	router      *gin.Engine
	computerSvc service.Computer
}

func NewHTTPTransport(computerSvc service.Computer) (HTTPTransport, error) {
	if computerSvc == nil {
		return nil, errors.New("computer service is required")
	}
	impl := httpTransportImpl{
		computerSvc: computerSvc,
	}
	impl.initRoutes()
	return &impl, nil
}

func (impl *httpTransportImpl) initRoutes() {
	router := gin.Default()
	router.Use(ginlogrus.Logger(logrus.StandardLogger()), gin.Recovery())
	router.NoRoute(impl.handle404)
	impl.router = router

	// CREATE
	router.POST("/api/computers", impl.handleComputerCreate)

	// READ
	router.GET("/api/computers", impl.handleComputerList)
	router.GET("/api/computers/:mac", impl.handleComputerGetByMacAddress)

	// UPDATE
	router.PUT("/api/computers/:mac", impl.handleComputerUpdate)
	router.POST("/api/computers/:mac/assign-employee", impl.handleComputerAssignEmployee)

	// DELETE
	router.DELETE("/api/computers/:mac", impl.handleComputerDelete)
}

func (impl *httpTransportImpl) Run(address ...string) error {
	return impl.router.Run(address...)
}

func (impl *httpTransportImpl) handleComputerCreate(c *gin.Context) {
	var newComputer models.Computer
	if err := c.ShouldBindBodyWithJSON(&newComputer); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, newErrorResponse(
			TypeValidationFailed,
			"Invalid request body",
			err,
		))
		return
	}
	if err := impl.computerSvc.Create(&newComputer); err != nil {
		// This could use some more sophisticated error handling that does not output any DB internals
		c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
			TypeOperationFailed,
			"Failed to create computer",
			err,
		))
		return
	}
	// Opted for no content for write operations - we could also return the full entity here
	c.Status(http.StatusNoContent)
}

func (impl *httpTransportImpl) handleComputerGetByMacAddress(c *gin.Context) {
	macAddress := handleMacAddressInPath(c)
	if macAddress == "" {
		return
	}
	computer, err := impl.computerSvc.GetByMAC(macAddress)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
			TypeOperationFailed,
			"Failed to read computer",
			err,
		))
		return
	}
	if computer == nil {
		c.AbortWithStatusJSON(http.StatusNotFound, newErrorResponse(
			TypeNotFound,
			"There is no computer with the given MAC address",
			nil,
		))
		return
	}
	c.JSON(http.StatusOK, computer)
}

func (impl *httpTransportImpl) handleComputerList(c *gin.Context) {
	// Special case for this param: We differentiate between value, empty string and no value
	employee, ok := c.GetQuery("employee")
	var employeeAbbreviation *string
	if ok {
		employee = strings.ToLower(employee)
		if !employeeRegex.MatchString(employee) {
			c.AbortWithStatusJSON(http.StatusBadRequest, newErrorResponse(
				TypeValidationFailed,
				"Invalid employee abbreviation: Must be empty string or three letters",
				nil,
			))
			return
		}
		employeeAbbreviation = &employee
	}
	list, err := impl.computerSvc.List(employeeAbbreviation)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
			TypeOperationFailed,
			"Failed to list computers",
			err,
		))
		return
	}
	c.JSON(http.StatusOK, list)
}

func (impl *httpTransportImpl) handleComputerUpdate(c *gin.Context) {
	macAddress := handleMacAddressInPath(c)
	if macAddress == "" {
		return
	}
	var newComputer models.Computer
	if err := c.ShouldBindBodyWithJSON(&newComputer); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, newErrorResponse(
			TypeValidationFailed,
			"Invalid request body",
			err,
		))
		return
	}
	if err := impl.computerSvc.Update(macAddress, &newComputer); err != nil {
		if errors.Is(err, repo.ErrNotExist) {
			c.AbortWithStatusJSON(http.StatusNotFound, newErrorResponse(
				TypeNotFound,
				"The selected computer does not exist",
				nil,
			))
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
				TypeOperationFailed,
				"Failed to update computer record",
				err,
			))
		}
		return
	}
}

func (impl *httpTransportImpl) handleComputerAssignEmployee(c *gin.Context) {
	macAddress := handleMacAddressInPath(c)
	if macAddress == "" {
		return
	}
	var request models.AssignmentRequest
	if err := c.ShouldBindBodyWithJSON(&request); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, newErrorResponse(
			TypeValidationFailed,
			"Invalid request body",
			err,
		))
		return
	}
	if err := impl.computerSvc.AssignToEmployee(macAddress, request.EmployeeAbbreviation); err != nil {
		if errors.Is(err, repo.ErrNotExist) {
			c.AbortWithStatusJSON(http.StatusNotFound, newErrorResponse(
				TypeNotFound,
				"The selected computer does not exist",
				nil,
			))
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
				TypeOperationFailed,
				"Failed to assign employee",
				err,
			))
		}
		return
	}
	c.Status(http.StatusNoContent)
}

func (impl *httpTransportImpl) handleComputerDelete(c *gin.Context) {
	macAddress := handleMacAddressInPath(c)
	if macAddress == "" {
		return
	}
	if err := impl.computerSvc.Delete(macAddress); err != nil {
		if errors.Is(err, repo.ErrNotExist) {
			c.AbortWithStatusJSON(http.StatusNotFound, newErrorResponse(
				TypeNotFound,
				"The selected computer does not exist",
				nil,
			))
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, newErrorResponse(
				TypeOperationFailed,
				"Failed to delete computer record",
				err,
			))
		}
		return
	}
	c.Status(http.StatusNoContent)
}

func (impl *httpTransportImpl) handle404(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusNotFound, newErrorResponse(
		"NOT_FOUND",
		"This is not the endpoint you are searching for",
		nil,
	))
}

func handleMacAddressInPath(c *gin.Context) models.MacAddress {
	var macAddress models.MacAddress
	// Users are free to use one of the supported mac address formats
	// Since colons need to be encoded, it makes most sense to use "-" as separator or no separator at all
	if err := macAddress.UnmarshalText([]byte(c.Param("mac"))); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, newErrorResponse(
			TypeValidationFailed,
			"A valid mac address is required",
			err,
		))
		return ""
	}
	return macAddress
}
