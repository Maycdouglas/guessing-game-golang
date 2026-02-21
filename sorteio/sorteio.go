package sorteio

import (
	crand "crypto/rand"
	"math/big"
	mr "math/rand"
)

// Sorteio retorna um número aleatório entre 1 e 100 (incluindo ambos).
//
// Estratégia:
// 1. Tenta usar `crypto/rand` para obter um inteiro seguro e não determinístico
//    para o intervalo [0,99] e então soma 1 para obter [1,100]. O uso de
//    `crypto/rand` é preferível quando se quer maior entropia/segurança.
// 2. Se `crypto/rand` falhar por algum motivo (leitura do gerador falha), o
//    código faz fallback para `math/rand` (apelidado de `mr`) e retorna
//    `mr.Intn(100) + 1`. `math/rand` é mais rápido mas não é seguro
//    criptograficamente; aqui serve como alternativa simples.
//
// Nota: `math/rand` precisa ser inicializado com uma seed (por exemplo,
// time.Now().UnixNano()) em algum lugar do programa se você quiser valores
// pseudo-aleatórios diferentes a cada execução. Como essa função é um utilitário
// simples, o caller pode inicializar `math/rand` no `main` se desejar.

func Sorteio() int {
	// Tenta gerar um número entre 0 e 99 usando crypto/rand
	n, err := crand.Int(crand.Reader, big.NewInt(100))
	if err == nil {
		// Converte para int e ajusta para o intervalo 1..100
		return int(n.Int64()) + 1
	}

	// Fallback para math/rand caso crypto/rand não esteja disponível
	return mr.Intn(100) + 1
}
