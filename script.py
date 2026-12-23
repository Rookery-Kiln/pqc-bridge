import subprocess

def main():
    choice=input("what tot do :").lower().strip()
    subprocess.run("go run ./cmd/pqc-bridge")
    if choice == "e" or choice == "encrypt":
        print("encrypting...")
        subprocess.run("go run ./cmd/pqc-bridge encrypt notes.txt keys\\bob_public.key")
    if choice == "d" or choice == "decrypt":
        print("decrypting ...")
        subprocess.run("go run ./cmd/pqc-bridge decrypt notes.txt.pqc keys\\bob_private.key")

if "__main__" == __name__:
    main()