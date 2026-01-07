package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi dari set formatter
func TestFormatter(t *testing.T) {
	// membuat object logger baru
	logger := logrus.New()

	// mengubah format log akan menjadi json
	// isi nya masih sama, terdpaat level, info dan time
	logger.SetFormatter(&logrus.JSONFormatter{})

	// membuat log baru
	logger.Info("Hello Logging")
	logger.Warn("Hello Logging")
	logger.Error("Hello Logging")
}