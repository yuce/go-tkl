package tickle_test

import (
	"testing"

	"codeberg.org/yuce/tickle/go-tickle"
)

func BenchmarkUnmarshalToMapSimple(b *testing.B) {
	input := []byte(benchText1)
	for i := 0; i < b.N; i++ {
		m := make(map[string]any)
		if err := tickle.Parse(input, m); err != nil {
			panic(err)
		}
	}
}

func BenchmarkUnmarshalToMapComplex(b *testing.B) {
	input := []byte(complex1)
	for i := 0; i < b.N; i++ {
		m := make(map[string]any)
		if err := tickle.Parse(input, m); err != nil {
			panic(err)
		}
	}
}

const benchText1 = `key1: true`

const complex1 = `
    # Sample configuration

    bind: "https://01.pilosa.local:10101"
    data_dir: "/tmp/data"

    cluster.coordinator: true

    tls: {
        certificate: "pilosa.local.crt"
        key: "pilosa.local.key"
        skip_verify: true
    }

    gossip: {
        seeds: [
            "01.pilosa.local:15000"
            "02.pilosa.local:15000"
        ]
        port: 15000
        key: "pilosa.local.gossip32"
    }
`
