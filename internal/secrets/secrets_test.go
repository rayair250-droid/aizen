package secrets

import "testing"

func TestDetectsRealSecrets(t *testing.T) {
	real := []string{
		`aws_key = "AKIAIOSFODNN7HJKLMNB"`,
		`SECRET_KEY = "x8Kf9wP2mQ7vL4nR3sT6"`,
		`-----BEGIN RSA PRIVATE KEY-----`,
		`db = "postgres://user:S3cr3tP4ss@db:5432/app"`,
	}
	for _, line := range real {
		if d := Detect(line); len(d) == 0 {
			t.Errorf("should detect a secret in: %q", line)
		}
	}
}

func TestIgnoresFalsePositives(t *testing.T) {
	clean := []string{
		`SECRET_KEY = os.environ["SECRET_KEY"]`, // env reference
		`password = "${DB_PASSWORD}"`,           // shell reference
		`api_key: process.env.API_KEY`,          // node reference
		`password="test"`,                       // too short
		`password = "changeme123456"`,           // placeholder word
		`SECRET_KEY=<your-secret-key-here>`,     // placeholder
		`# set the password in the .env file`,   // doc/comment, no literal
		`def check_password(pwd):`,              // code identifier
		`password = "aaaaaaaaaaaaaaaa"`,         // 16 chars but low entropy
	}
	for _, line := range clean {
		if d := Detect(line); len(d) != 0 {
			t.Errorf("false positive on %q -> %v", line, d)
		}
	}
}
