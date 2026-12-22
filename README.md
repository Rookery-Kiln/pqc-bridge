# PQC bridge
pqc bridge project explores post-quantum cryptography through secure file sharing

The goal is to make post-quantum cryptography easier to understand and use by building a practicle application that lets users encrypt files for other people using cryptographic algorithms.

## How it works
pqc bridge uses:
 - ML-KEM-768 for post-quantum key establishment
 - AES-256-GCM for autenticated file encryption
 - Go for the cryptographic ackend

The sender encrypts a file using the recipient`s public key.The recipient decrypt the file using their private key.
The encrypted file can be shared through any file sharing method without exposing the original contents.

## Current status
pqc bridge is an experimental project

the current version supports    
 - Generating and saving a key pair.
 - Exporting a public key.
 - Encrypting a file for a recipient.
 - Decrypting a file using the recipient's private key.

## Geting started
### generate a key pair
```bash
go run ./cmd/pqc-bridge
```
### Encrypt a file
```bash
 go run ./cmd/pqc-bridge encrypt notes.txt keys\bob_public.key
```
### Decrypt a file
```bash
go run ./cmd/pqc-bridge decrypt notes.txt.pqc keys\bob_private.key 
```

## Security Notice
The current implitation is a prototype.Private keys are not yet protected.
Do not use for confidential files or production systems.
<!--
## GOALS
- Build a practical post-quantum file sharing application
- Help developers explore pqc
-->



