package main

import (
	"fmt"
)

type Veiculo struct {
	modelo string
}

type Pessoa struct {
	nome string
	idade int
	// Embedded Struct ou structs anônimas
	Veiculo
}

func main() {
	pessoa := Pessoa{nome: "Francisco", idade: 22, Veiculo: Veiculo{modelo: "Porshe"}}

	fmt.Println(pessoa.nome)
	fmt.Println(pessoa.modelo)
}