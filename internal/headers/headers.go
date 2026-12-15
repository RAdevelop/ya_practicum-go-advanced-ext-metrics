// Package headers предоставляет список названий заголовков для передачи по http.
package headers

const HashHeader = "HashSHA256"

// EncryptedHeader маркирует тело запроса как зашифрованное (RSA-OAEP + AES-GCM).
const EncryptedHeader = "X-Encrypted"

// EncryptedValue — значение EncryptedHeader при использовании crypto.Encrypt.
const EncryptedValue = "rsa-aes-gcm"

const RealIPHeader = "X-Real-IP"
