package main

import (
	"crypto/mlkem"
	"fmt"
	"log"
	"os"
	"path/filepath"
	pqc "github.com/roockery-kiln/pqc-bridge/internal/crypto"
	//"golang.org/x/text/cases"
)

func main(){

	if len(os.Args) > 1{
		switch os.Args[1]{
		case "encrypt":
			if len(os.Args) != 4{
				log.Fatal("usage: pqc-bridge encrypt <file> <public-key>")
			}

			if err := pqc.EncryptFile(os.Args[2],os.Args[3])
			err != nil {
				log.Fatal(err)
			}
			return
		
		case "decrypt":
			if len(os.Args) != 4{
				log.Fatal("Usage: pqc-bridge decrypt <file.pqc> <private-key>")
			}

			if err := pqc.DecryptFile(os.Args[2],os.Args[3]);
			err != nil{
				log.Fatal(err)
			}
			return
		}
	}

	keyDir := "keys"

	err := os.MkdirAll(keyDir,0700)
	if err != nil{
		log.Fatal(err)
	}

	privateKeyPath := filepath.Join(keyDir,"bob_private.key")
	publicKeyPath := filepath.Join(keyDir,"bob_public.key")

	var privateKey *mlkem.DecapsulationKey768

	privateKeyBytes,err := os.ReadFile(privateKeyPath)
	if err == nil{
		privateKey,err = mlkem.NewDecapsulationKey768(privateKeyBytes)
	
	  //privateKey,err := mlkem.GenerateKey768()
	  	if err != nil{
	    	log.Fatal(err)
	 	}
		fmt.Println("loaded Bobs existing key pair")
	}else if os.IsNotExist(err){

		privateKey,err = mlkem.GenerateKey768()
		if err != nil{
		  log.Fatal(err)
		}
		err = os.WriteFile(privateKeyPath,privateKey.Bytes(),0600)
		if err != nil{
			log.Fatal(err)
		}
		fmt.Println("generated Bob's new key pair.")
	}else{
		log.Fatal(err)
	}

	publicKey := privateKey.EncapsulationKey()

	err = os.WriteFile(publicKeyPath,publicKey.Bytes(),0600)
	if err != nil{
		log.Fatal(err)
	}


	fmt.Println("Algorithm: ML-KEM-768")
	fmt.Println("public key",publicKeyPath)
	fmt.Println("private key",privateKeyPath)
	fmt.Println("public key size:",len(publicKey.Bytes()),"bytes")
	fmt.Println("private key seed size:",len(privateKey.Bytes()),"bytes")
	
}


