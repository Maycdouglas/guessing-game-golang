package main

import (
	"fmt"
	"guessing-game-golang/outin"
	"guessing-game-golang/sorteio"
)

func main() {
	fmt.Println("GUESSING GAME!")
	fmt.Println("====================")
	fmt.Println("Adivinhe o número entre 1 e 100!")

	var numero, palpite, contador int

	numero = sorteio.Sorteio()
	palpite = outin.ReadInt("Digite um inteiro: ")

	for contador < 10 {
		if palpite == numero {
			fmt.Println("Parabéns! Você acertou o número!")
			fmt.Println("O número era:", numero)
			return
		} else if palpite > numero {
			fmt.Println("Seu palpite é maior que o número sorteado.")
		} else {
			fmt.Println("Seu palpite é menor que o número sorteado.")
		}
		contador++
		palpite = outin.ReadInt("Digite um novo inteiro: ")
	}

}