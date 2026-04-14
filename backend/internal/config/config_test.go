package config

import "testing"

func TestMySQLDSNIncludesConfiguredConnectionFields(t *testing.T) {
	cfg := Config{
		MySQLHost:   "127.0.0.1",
		MySQLPort:   "3306",
		MySQLDB:     "questionnaire_test",
		MySQLUser:   "questionnaire",
		MySQLPass:   "secret",
		MySQLParams: "charset=utf8mb4&parseTime=True&loc=Local",
	}

	dsn := cfg.MySQLDSN()
	expected := "questionnaire:secret@tcp(127.0.0.1:3306)/questionnaire_test?charset=utf8mb4&parseTime=True&loc=Local"

	if dsn != expected {
		t.Fatalf("expected dsn %q, got %q", expected, dsn)
	}
}
