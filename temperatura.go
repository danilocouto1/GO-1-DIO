package main

import "fmt"

const ebulicao_celsius = 100

func main() {
	temperatura_celsius := ebulicao_celsius
	temperatura_kelvis := float64(temperatura_celsius) + 273.15
	fmt.Println("A Temperatura de ebulição da água em  Kelvin é ªK", temperatura_kelvis)
	fmt.Println("A Temperatura de ebulição da água em  Celsius é ªC", temperatura_celsius)
}
