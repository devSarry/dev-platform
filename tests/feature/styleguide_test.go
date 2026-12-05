package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheStyleGuideRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/style-guide").AssertOK().AssertInertia("StyleGuide")
}
