package main

import (
	"encoding/json"
	"fmt"
)

type persion struct {
	Name string `json:"personName"`
	Age  int    `json:"-"`
	City string `json:"city"`
}

func main() {
	p := persion{
		Name: "Ashik",
		Age:  38,
		City: "Kushtia",
	}

	rawJson, err := json.Marshal(p)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(rawJson))
}
