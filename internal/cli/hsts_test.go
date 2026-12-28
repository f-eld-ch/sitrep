package cli

import (
	"context"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestHSTSOptions(t *testing.T) {
	cases := map[string]struct {
		hsts      bool
		publicURL string
		tlsOn     bool
		want      int
	}{
		"off by default, even with TLS":               {hsts: false, tlsOn: true, want: 0},
		"on with TLS":                                 {hsts: true, tlsOn: true, want: 1},
		"on with an https public url":                 {hsts: true, publicURL: "https://sitrep.example.ch", want: 1},
		"ignored with an http public url":             {hsts: true, publicURL: "http://sitrep.example.ch", want: 0},
		"ignored without TLS or public url":           {hsts: true, want: 0},
		"ignored with a public url that is not a url": {hsts: true, publicURL: "sitrep.example.ch", want: 0},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			v := viper.New()
			v.Set("hsts", tc.hsts)
			v.Set("public-url", tc.publicURL)

			assert.Len(t, hstsOptions(context.Background(), v, tc.tlsOn), tc.want)
		})
	}
}
