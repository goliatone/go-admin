package admin

import (
	"slices"
	"testing"
	"time"
)

func TestPreviewServiceRefusesLinksSignedWithThePublishedSecret(t *testing.T) {
	forger := &PreviewService{secret: []byte(publishedPreviewSecret)}
	links := map[string]func(*PreviewService) (string, error){
		"short": func(s *PreviewService) (string, error) { return s.Generate("story", "1", time.Hour) },
		"JWT":   func(s *PreviewService) (string, error) { return s.GenerateJWT("story", "1", time.Hour) },
	}
	for _, secret := range []string{"", " ", publishedPreviewSecret, "a secret of this host"} {
		for kind, sign := range links {
			forged, err := sign(forger)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = NewPreviewService(secret).Validate(forged); err == nil {
				t.Errorf("secret %q accepts a forged %s link", secret, kind)
			}
			own, err := sign(NewPreviewService(secret))
			if err != nil {
				t.Fatal(err)
			}
			token, err := NewPreviewService(secret).Validate(own)
			if err != nil || token.EntityType != "story" || token.ContentID != "1" {
				t.Errorf("secret %q refuses its own %s link: %+v, %v", secret, kind, token, err)
			}
			if _, err = NewPreviewService("another secret").Validate(own); err == nil {
				t.Errorf("another secret accepts the %s link of secret %q", kind, secret)
			}
		}
	}
}

func TestAdminTellsOperatorsAboutAMissingPreviewSecret(t *testing.T) {
	const message = "Config.PreviewSecret is not set: preview links end with a restart and work on one instance only"
	for _, one := range []struct {
		name, secret string
		features     []FeatureKey
		want         bool
	}{
		{"without a secret", "", []FeatureKey{FeatureCMS}, true},
		{"with the published text", publishedPreviewSecret, []FeatureKey{FeatureCMS}, true},
		{"with a secret", "a secret of this host", []FeatureKey{FeatureCMS}, false},
		{"without a CMS", "", nil, false},
	} {
		logger := &captureAdminLogger{}
		adm := mustNewAdmin(t, Config{PreviewSecret: one.secret}, Dependencies{FeatureGate: featureGateFromKeys(one.features...), Logger: logger})
		if adm.config.PreviewSecret != one.secret {
			t.Errorf("%s: the configuration now has the secret %q", one.name, adm.config.PreviewSecret)
		}
		if logged := logger.count("warn", message) == 1; logged != one.want {
			t.Errorf("%s: logged %v, want %v", one.name, logged, one.want)
		}
		if found := slices.ContainsFunc(adm.RunDoctor(t.Context()).Findings, func(finding DoctorFinding) bool {
			return finding.Code == "cms.preview_secret.missing"
		}); found != one.want {
			t.Errorf("%s: doctor finding %v, want %v", one.name, found, one.want)
		}
	}
}
