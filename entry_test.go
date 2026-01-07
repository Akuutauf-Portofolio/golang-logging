package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi untuk entry
func TestEntry(t *testing.T) {
	// membuat object logger baru
	logger := logrus.New()

	// mengubah format log menjadi json
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// pada saat membuat log kita hanya mengirimkan informasi message berupa string,-
	// namun proses dibelakangnya ternyata kita membuat object namanya entry
	// yang kemudian entry tersebut nantinya akan dikonversi menjadi log

	// nah kita juga bisa membuat entry secara manual yang berisikan beberapa informasi pada-
	// object entry tersebut, dengan mengunnkan function logrus.NewEntry()

	// membuat object entry manual, membutuhkan parameter berupa logger
	entry := logrus.NewEntry(logger)

	// mengisikan beberapa informasi ke object entry
	entry.WithField("username", "akuutauf")
	entry.Info("Hello Entry") // melakukan proses log dari object entry
	
}