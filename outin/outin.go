package outin

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadInt lê do console até o usuário digitar um inteiro válido.
// O parâmetro prompt é exibido antes da leitura. Retorna o inteiro lido.
func ReadInt(prompt string) int {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erro de leitura:", err)
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			fmt.Fprintln(os.Stderr, "Entrada vazia — digite um inteiro.")
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Valor inválido — digite um número inteiro.")
			continue
		}
		return n
	}
}