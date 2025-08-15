package models_test

import (
	"testing"

	"github.com/derWhity/inventory-example/internal/models"
	"github.com/stretchr/testify/assert"
)

var macUnmarshalTestCases = []struct {
	msg      string
	data     string
	expected models.MacAddress
	error    bool
}{
	{"An empty string should yield an error", "", "", true},
	{"A valid address should be loaded correctly (:)", "aa:bb:cc:dd:ee:ff", "aa:bb:cc:dd:ee:ff", false},
	{"A valid address should be loaded correctly (-)", "aabbccddeeff", "aa:bb:cc:dd:ee:ff", false},
	{"A valid address should be loaded correctly ()", "aa-bb-cc-dd-ee-ff", "aa:bb:cc:dd:ee:ff", false},
	{"A valid address should be converted to lowercase (:)", "1A:2b:3C:4d:5E:6f", "1a:2b:3c:4d:5e:6f", false},
	{"An illegal string should yield an error (numSegments)", "aa:bb:cc:dd", "", true},
	{"An illegal string should yield an error (illegalChar)", "aa:bb:cX:dd:ee:ff", "", true},
	{"An illegal string should yield an error (illegalSeparator)", "aa:bb:cc:dd:ee|ff", "", true},
}

func TestMacUnmarshal(t *testing.T) {
	for _, testCase := range macUnmarshalTestCases {
		var testVar models.MacAddress
		err := testVar.UnmarshalText([]byte(testCase.data))
		if testCase.error {
			assert.Error(t, err, testCase.msg)
			assert.Equal(t, models.MacAddress(""), testVar, testCase.msg)
		} else {
			assert.Nil(t, err, testCase.msg)
			assert.Equal(t, testCase.expected, testVar, testCase.msg)
		}
	}
}
