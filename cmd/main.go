package main

import (
	"fmt"
	"math/rand"
	"time"

	"homework5/internal/commission"
	"homework5/internal/receipt"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	var sName, sSurname string
	var rName, rSurname string
	var card string
	var amount int
	var card_type int

	fmt.Print("Имя отправителя:  ")
	fmt.Scan(&sName)

	fmt.Print("Фамилия отправителя: ")
	fmt.Scan(&sSurname)

	fmt.Print("Имя получателя: ")
	fmt.Scan(&rName)

	fmt.Print("Фамилия получателя:  ")
	fmt.Scan(&rSurname)

	fmt.Print("Номер карты:  ")
	fmt.Scan(&card)

	fmt.Print("Введите сумму:  ")
	fmt.Scan(&amount)

	if !commission.IsValidAmount(amount) {
		fmt.Println("Ошибка суммы")
		return
	}

	fmt.Print("Alif карта? (1/0): ")
	fmt.Scan(&card_type)

	isAlif := card_type == 1

	nalog, itogo := commission.Calculate(amount, isAlif)

	fmt.Printf("\n~~~~~~~~~~~~~~Электронный чек~~~~~~~~~~~~~~\n")
	fmt.Printf("Отправитель: %s\n", receipt.FullName(sName, sSurname))
	fmt.Printf("Получатель: %s\n", receipt.FullName(rName, rSurname))
	fmt.Printf("Номер транзакции: %d\n", receipt.GenerateID())
	fmt.Printf("Счёт: %s\n", receipt.MaskCard(card))
	fmt.Printf("Дата и время: %s\n", receipt.GetTime())
	fmt.Printf("Сумма: %d сум\n", amount)
	fmt.Printf("Комиссия: %d сум\n", nalog)
	fmt.Printf("Итого: %d сум\n", itogo)
	fmt.Printf("Статус: Исполнено\n")
	fmt.Printf("~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~\n")
}
