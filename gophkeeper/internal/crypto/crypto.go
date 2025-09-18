// Package crypto содержит функции для симметричного шифрования и дешифрования данных.
// Используется алгоритм AES-GCM, а ключ генерируется из пароля пользователя
// с помощью функции деривации ключа PBKDF2.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

// DeriveKey генерирует 32-байтный ключ шифрования из пароля и "соли" с помощью PBKDF2.
// В качестве соли используется статическое значение (заглушка), в реальном приложении
// рекомендуется использовать уникальную соль для каждого пользователя.
func DeriveKey(password string, salt []byte) []byte {
	if salt == nil {
		salt = []byte("static-salt-for-gophkeeper") // ЗАГЛУШКА
	}
	return pbkdf2.Key([]byte(password), salt, 4096, 32, sha256.New)
}

// Encrypt шифрует данные (plaintext) с использованием ключа и алгоритма AES-GCM.
// Возвращает шифротекст, который включает в себя nonce (случайное число, используемое один раз).
func Encrypt(plaintext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Шифротекст будет содержать nonce в начале.
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt расшифровывает данные (ciphertext), зашифрованные функцией Encrypt.
// Требует тот же ключ, который использовался для шифрования.
// Извлекает nonce из шифротекста для корректной расшифровки.
func Decrypt(ciphertext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}
