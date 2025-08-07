package tests

import (
	"PV_Model/models"
	"testing"
)

func TestPhilosopher(t *testing.T) {
	rw := models.NewPhilosopher(5)
	rw.Run()
}
