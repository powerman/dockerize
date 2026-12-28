package main

import (
	urlpkg "net/url"
	"testing"
)

func TestRedactURL(tt *testing.T) {
	tt.Parallel()

	tests := []struct {
		url  string
		want string
	}{
		{"tcp://db:5432", "tcp://db:5432"},
		{"mysql://user:s3cret@db/name?b=2&a=1", "mysql://user:xxxxx@db/name?b=2&a=1"},
		{"postgres://user@db/name?password=s3cret", "postgres://user@db/name?password=xxxxx"},
		{"postgres://user:s3cret@db?b=%2F&password=s3%26cret&a=1", "postgres://user:xxxxx@db?b=%2F&password=xxxxx&a=1"},
		{"postgres://db?password=s3cret&password=s3cret", "postgres://db?password=xxxxx&password=xxxxx"},
		{"postgres://db?sslpassword=s3cret", "postgres://db?sslpassword=xxxxx"},
		{"postgres://db?passfile=/pgpass", "postgres://db?passfile=/pgpass"},
	}
	for _, tc := range tests {
		tt.Run(tc.url, func(tt *testing.T) {
			tt.Parallel()
			t := checkT(tt)
			u, err := urlpkg.Parse(tc.url)
			t.Nil(err)
			t.Equal(redactURL(u), tc.want)
			t.Equal(u.String(), tc.url)
		})
	}
}
