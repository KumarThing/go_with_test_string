package main

import(
	"fmt"
)
const (
	spanish = "Spanish"
	french = "French"

	englishGreeting = "Hello, "
	spanishGreeting = "Hola, "
	frenchGreeting = "Bonjor, "
)

func Hello(name string, language string) string{
	if name == " " {
		name = "world"
	}
	return greeting(language) + name
}

func greeting(language string) (ans string){
	switch language{
	case spanish: 
		ans = spanishGreeting
	case french:
		ans = frenchGreeting
	default :
		ans = englishGreeting

	}
	return 
}
func main() {
	fmt.Println(Hello(" ", "Spanish"))
}