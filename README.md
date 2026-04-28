# Temperatura

Um programa simples em Go que calcula e exibe a temperatura de ebulição da água em diferentes escalas.

## Descrição

Este projeto contém um arquivo `temperatura.go` que demonstra conceitos básicos de programação em Go, incluindo constantes, conversões de tipos e saída formatada. O programa calcula a temperatura de ebulição da água (100°C) e a converte para Kelvin.

## Funcionalidades

- Definição de constantes para temperaturas.
- Conversão de Celsius para Kelvin.
- Impressão formatada dos resultados.

## Pré-requisitos

- Go instalado (versão 1.16 ou superior).
- Ambiente de desenvolvimento configurado.

## Instalação

1. Certifique-se de que o Go está instalado.
2. Clone ou copie o arquivo `temperatura.go` para o seu diretório de trabalho.

## Uso

Para executar o programa, navegue até o diretório onde o arquivo está localizado e execute:

```bash
go run temperatura.go
```

## Exemplo de Saída

```
A Temperatura de ebulição da água em  Kelvin é ªK 373.15
A Temperatura de ebulição da água em  Celsius é ªC 100
```

## Código Fonte

O código principal está em `temperatura.go`:

```go
package main

import "fmt"

const ebulicao_celsius = 100

func main() {
	temperatura_celsius := ebulicao_celsius
	temperatura_kelvis := float64(temperatura_celsius) + 273.15
	fmt.Println("A Temperatura de ebulição da água em  Kelvin é ªK", temperatura_kelvis)
	fmt.Println("A Temperatura de ebulição da água em  Celsius é ªC", temperatura_celsius)
}
```

## Notas

- O programa utiliza constantes fixas para a temperatura de ebulição da água.
- A conversão para Kelvin é feita adicionando 273.15 ao valor em Celsius.
- Este é um exemplo educacional para demonstrar conceitos básicos de Go.

## Contribuição

Sinta-se à vontade para contribuir com melhorias, correções ou extensões do programa.

## Licença

Este projeto é de domínio público. Use e modifique conforme necessário.