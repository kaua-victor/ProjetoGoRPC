package main

import (
	"bufio"
	"fmt"
	remotelist "ifpb/remotelist/pkg"
	"net/rpc"
	"os"
	"strconv"
	"strings"
)

func main() {
	client, err := rpc.Dial("tcp", "localhost:5000")
	if err != nil {
		fmt.Println("Erro ao conectar:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n==== MENU RPC LISTAS ====")
		fmt.Println("1 - Append")
		fmt.Println("2 - Get")
		fmt.Println("3 - Remove")
		fmt.Println("4 - Size")
		fmt.Println("5 - Sair")
		fmt.Print("Escolha: ")

		opStr, _ := reader.ReadString('\n')
		opStr = strings.TrimSpace(opStr)
		op, _ := strconv.Atoi(opStr)

		switch op {

		case 1: // APPEND
			fmt.Print("ID da lista: ")
			listID, _ := reader.ReadString('\n')
			listID = strings.TrimSpace(listID)

			fmt.Print("Valor para inserir: ")
			valStr, _ := reader.ReadString('\n')
			valStr = strings.TrimSpace(valStr)

			val, err := strconv.Atoi(valStr)
			if err != nil {
				fmt.Println("Valor inválido! Digite apenas números.")
				continue
			}

			var reply bool
			err = client.Call("RemoteList.Append",
				remotelist.AppendArgs{ListID: listID, Value: val},
				&reply)

			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Println("Valor inserido com sucesso!")
			}

		case 2: // GET
			fmt.Print("ID da lista: ")
			listID, _ := reader.ReadString('\n')
			listID = strings.TrimSpace(listID)

			fmt.Print("Índice: ")
			iStr, _ := reader.ReadString('\n')
			iStr = strings.TrimSpace(iStr)

			i, err := strconv.Atoi(iStr)
			if err != nil {
				fmt.Println("Índice inválido! Digite apenas números.")
				continue
			}

			var value int
			err = client.Call("RemoteList.Get",
				remotelist.GetArgs{ListID: listID, Index: i},
				&value)

			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Println("Valor retornado:", value)
			}

		case 3: // REMOVE
			fmt.Print("ID da lista: ")
			listID, _ := reader.ReadString('\n')
			listID = strings.TrimSpace(listID)

			var removed int
			err := client.Call("RemoteList.Remove",
				remotelist.RemoveArgs{ListID: listID},
				&removed)

			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Println("Elemento removido:", removed)
			}

		case 4: // SIZE
			fmt.Print("ID da lista: ")
			listID, _ := reader.ReadString('\n')
			listID = strings.TrimSpace(listID)

			var size int
			err := client.Call("RemoteList.Size", remotelist.SizeArgs{ListID: listID}, &size)

			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Println("Tamanho da lista:", size)
			}

		case 5:
			fmt.Println("Saindo...")
			return

		default:
			fmt.Println("Opção inválida!")
		}
	}
}
