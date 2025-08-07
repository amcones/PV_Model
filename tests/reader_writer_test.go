package tests

import (
	"PV_Model/models"
	"testing"
)

func TestReaderWriter(t *testing.T) {
	rw := models.NewReaderWriter()

	rw.Run(2, 3)
}
