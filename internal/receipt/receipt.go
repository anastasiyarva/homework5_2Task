package receipt

import (
	"math/rand"
	"strings"
	"time"
)

func MaskCard(card string) string {
	return "UZCARD**" + card[len(card)-4:]
}

func GenerateID() int {
	return rand.Intn(900000000) + 100000000
}

func GetTime() string {
	return time.Now().Format("02.01.2006 15:04")
}

func FullName(name string, surname string) string {
	return strings.ToUpper(surname + " " + name)
}
