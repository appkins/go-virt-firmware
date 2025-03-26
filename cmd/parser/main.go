package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/appkins/go-virt-firmware/pkg/varstore"
)

func main() {
	filename := flag.String("file", "", "Path to the EDK2 varstore file")
	flag.Parse()

	if *filename == "" {
		log.Fatal("Please provide a varstore file using the -file flag")
	}

	edk2VarStore, err := varstore.NewEdk2VarStore(*filename)
	if err != nil {
		log.Fatalf("Error initializing Edk2VarStore: %v", err)
	}

	varList := edk2VarStore.GetVarList()
	for name, variable := range varList {
		fmt.Printf("Variable Name: %s, GUID: %s, Attributes: %d\n", name, variable.GUID, variable.Attributes)
	}

	err = edk2VarStore.WriteVarstore("output.varstore", varList)
	if err != nil {
		log.Fatalf("Error writing varstore: %v", err)
	}

	fmt.Println("Varstore written successfully.")
}
