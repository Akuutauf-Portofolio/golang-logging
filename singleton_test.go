package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi logrus singleton
func TestSingleton(t *testing.T) {
	// logrus singleton bisa langsung membuat object / logging baru tanpa membuat logger,-
	// namun disarankan untuk membuat object baru (logger), untuk implementasi logging nya
	
	// membuat logging baru
	logrus.Info("Hello Info")
	logrus.Warn("Hello Warning")

	// mengubah format logging nya menjadi json
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// membuat logging baru
	logrus.Info("Hello Info")
	logrus.Warn("Hello Warning")
}