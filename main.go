package main


import (
	"fmt"
	"os"
	"bufio"
)

const (
	Reset     = "\033[0m"
	Vermelho  = "\033[31m"
	Verde     = "\033[32m"
	Ciano     = "\033[36m"
)

var tarefas []string 

func pular_linha() {
	fmt.Println("")
}

func menu() {
	fmt.Println(Ciano + "=== TO-DO GOLANG ===" + Reset)
	fmt.Println("1. adicionar tarefa")
	fmt.Println("2. ver tarefas")
	fmt.Println("3. remover tarefas")
	fmt.Println(Vermelho + "0. sair do programa" + Reset)
	fmt.Print("entrada: ")
}

func imprimir_tarefas() {
	if len(tarefas) == 0 {
		fmt.Println(Vermelho + "adicione uma tarefa primeiro" + Reset)
		return
	} else {
		for i, t := range tarefas {
    		fmt.Printf("%d. %s\n", i+1, t)
		}
	}
}

func verificacao(pergunta int) {
	switch pergunta {
	case 1:
		adicionar_tarefa()
	case 2:
		ver_tarefas()
	case 3:
		remover_tarefas()
	case 0:

	default:
		fmt.Println(Vermelho + "opção invalida!" + Reset)
	}
}

func adicionar_tarefa() {
	fmt.Print("digite a tarefa: ")
	
	
	scanner := bufio.NewScanner(os.Stdin)
	
	
	if scanner.Scan() {
		tarefa := scanner.Text()
		
		
		if tarefa == "" {
			fmt.Println(Vermelho + "a tarefa não pode ser vazia!" + Reset)
			return
		}
		
		tarefas = append(tarefas, tarefa)
		fmt.Println(Verde + "tarefa adicionada!" + Reset)
	}
}



func ver_tarefas() {
	imprimir_tarefas()
}

func remover_tarefas() {
	if len(tarefas) == 0 {
		fmt.Println(Vermelho + "adicione uma tarefa primeiro" + Reset)
		return
	}

	imprimir_tarefas()
	fmt.Print("\ndigite o indice da tarefa que quer remover: ")
	var input int
	fmt.Scanln(&input)

	indice := input - 1

	if indice < 0 || indice >= len(tarefas) {
		fmt.Println(Vermelho + "tarefa invalida" + Reset)
		return
	}

	tarefas = append(tarefas[:indice], tarefas[indice+1:]...)
	fmt.Println(Verde + "tarefa removida com sucesso!" + Reset)
}


func main() {
	var pergunta int
	for {
		menu()
		fmt.Scanln(&pergunta)
		pular_linha()
		verificacao(pergunta)
		pular_linha()
		if pergunta == 0 {
			break
		}
	}
}