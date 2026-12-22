package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/mlkem"
	"crypto/rand"
	//"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const(
	kemCiphertextSize = 1088
	gcmNonceSize = 12
)

func EncryptFile(inputPath,publicKeyPath string)error{
	publicKeyBytes, err := os.ReadFile(publicKeyPath)
	if err != nil{
		return err
	}

	publicKey,err := mlkem.NewEncapsulationKey768(publicKeyBytes)
	if err != nil{
		return fmt.Errorf("invalid public key:%w",err)
	}

	sharedKey,kemCiphertext := publicKey.Encapsulate()

	block,err := aes.NewCipher(sharedKey)
	if err != nil {
		return err
	}

	aead,err := cipher.NewGCM(block)
	if err != nil{
		return err
	}

	plaintext,err := os.ReadFile(inputPath)
	if err != nil{
		return err
	}

	nonce := make([]byte,gcmNonceSize)
	if _,err := rand.Read(nonce);
	err != nil{
		return err
	}

	ciphertext := aead.Seal(nil,nonce,plaintext,nil)

	outputPath := inputPath + ".pqc"
	output,err := os.Create(outputPath)
	if err != nil{
		return err
	}
	defer output.Close()

	if _,err := output.Write(kemCiphertext);
	err != nil{
		return  err
	}

	if _,err := output.Write(nonce); 
	err != nil{
		return err
	}

	if _,err := output.Write(ciphertext); 
	err != nil{
		return err
	}

	fmt.Println("Encripted file:",outputPath)
	return nil
}

func DecryptFile(inputPath,privateKeyPath string) error{
	privateKeyBytes,err := os.ReadFile(privateKeyPath)
	if err != nil{
		return err
	}

	privateKey,err := mlkem.NewDecapsulationKey768(privateKeyBytes)
	if err != nil{
		return fmt.Errorf("invalid private key %w",err)
	}

	input,err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()

	kemCiphertext := make([]byte,kemCiphertextSize)
	if _,err := io.ReadFull(input,kemCiphertext); 
	err != nil{
		return errors.New("invalid encrypted package")
	}

	nonce := make([]byte,gcmNonceSize)
	if _,err := io.ReadFull(input,nonce);
	err != nil{
		return  errors.New("invalid encrypted package")
	}

	ciphertext,err := io.ReadAll(input)
	if err != nil{
		return err
	}

	sharedKey,err := privateKey.Decapsulate(kemCiphertext)
	if err != nil{
		return err
	}

	block,err := aes.NewCipher(sharedKey)
	if err != nil {
		return err
	}

	aead,err := cipher.NewGCM(block)
	if err != nil{
		return err
	}

	plaintext,err := aead.Open(nil,nonce,ciphertext,nil)
	if err != nil{
		return errors.New("decryption failed incorrect key or corrupted file")
	}

	outputPath := inputPath + ".decrypted"
	if err := os.WriteFile(outputPath,plaintext,0600); 
	 err != nil{
		return err
	 }

	 fmt.Println("decrypted file:",outputPath)
	 return nil
} 
