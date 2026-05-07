package main

import (
	"fmt"

	"github.com/skamuzu/glo-ecommerce/internal/config"
)

func main() {

	config.Load()

	fmt.Println("PORT" + config.K.String("PORT"))
}
