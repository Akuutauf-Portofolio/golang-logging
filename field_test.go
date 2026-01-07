package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi field pada logrus
func TestField(t *testing.T) {
	// membuat object logger baru
	logger := logrus.New()

	// melihat format ke dalam bentuk json dengan withfield
	logger.SetFormatter(&logrus.JSONFormatter{})

	// field itu adalah informasi yang terdapat pada logger, seperti time, level dan message
	// untuk menambahkan field baru bisa menggunakan function logger.WithField
	// yang mana membutuhkan 2 parameter, key dan value (interface)
	// kita bisa menambahkan field lebih dari satu field baru pada log
	
	// menambahkan logging info dengan sebuah field baru
	logger.WithField("username", "akuutauf").Info("Hai Akuutauf telah berhasil login")

	// menambahkan logging info dengan lebih dari satu field baru
	logger.WithField("firstname", "Taufik").WithField("lastname", "Hidayat").Info("Haii...")
}

// implementasi with fields
func TestFields(t *testing.T) {
	// membuat object log baru
	logger := logrus.New()

	// melihat format ke dalam bentuk json dengan withfield
	logger.SetFormatter(&logrus.JSONFormatter{})

	// menambahkan beberapa field ke dalam log
	// dengan menggunakan function logger.WithFields, kita bisa menambahkan lebih daris satu field dengan cepat
	// untuk formatnya seperti map[string]interface{}
	logger.WithFields(
		logrus.Fields{
			"username": "akuutauf",
			"familyName": "hidayat",
		},
	).Info("Hello Logging")
}