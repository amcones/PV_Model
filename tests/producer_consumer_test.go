package tests

import (
	"PV_Model/models"
	"testing"
)

func TestProducerConsumer(t *testing.T) {
	pc := models.NewProducerConsumer(3)
	pc.Run(2, 3)
}
