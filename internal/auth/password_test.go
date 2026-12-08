package auth

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("q-demo-2026")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "q-demo-2026" {
		t.Fatal("password was not hashed")
	}
	if !VerifyPassword(hash, "q-demo-2026") {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
}

func TestPasswordSaltDiffers(t *testing.T) {
	a, err := HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("same")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two hashes of the same password are identical")
	}
}

func TestVerifyRejectsGarbage(t *testing.T) {
	for _, encoded := range []string{"", "plaintext", "$argon2i$v=19$m=1,t=1,p=1$x$y"} {
		if VerifyPassword(encoded, "x") {
			t.Fatalf("accepted invalid hash %q", encoded)
		}
	}
}
