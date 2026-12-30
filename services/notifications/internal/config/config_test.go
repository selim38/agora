package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name, key, from string
		wantErr         bool
	}{
		{name: "valeurs par défaut", key: "cle"},
		{name: "expéditeur choisi", key: "cle", from: "Agora <places@agora.test>"},
		{name: "sans clé de service", wantErr: true},
		{name: "expéditeur invalide", key: "cle", from: "agora", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SERVICE_API_KEY", tt.key)
			t.Setenv("MAIL_FROM", tt.from)
			if _, err := Load(); (err != nil) != tt.wantErr {
				t.Errorf("erreur = %v, attendue : %v", err, tt.wantErr)
			}
		})
	}
}
