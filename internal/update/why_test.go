package update

import "testing"

func TestWhyNot(t *testing.T) {
	for _, c := range []struct {
		number int
		wrote  string
		users  []string
		want   string
	}{
		{1602, "", nil, Admin},
		{1625, "", nil, Policy},
		{1618, "", []string{"Backup"}, Busy},
		{1603, "Product: AnyOwl -- Error 1601. Out of disk space -- Volume: 'C:'; required space: 26,000 KB", nil, Full},
		{1603, "Product: AnyOwl -- Error 1310. Error writing to file: C:\\x\\anyowlw.exe.  System error 0.", nil, Held},
		{1603, "Product: AnyOwl -- Error 1310. Error writing to file: C:\\x\\anyowlw.exe.  System error 112.", nil, Full},
		{1603, "", []string{"Backup"}, Held},
		{1603, "The error code is 2613.", nil, Failed},
		{1, "curl: (6) Could not resolve host: github.com", nil, Offline},
		{1, "Error: No space left on device @ rb_sysopen", nil, Full},
		{1, "Error: something", nil, Failed},
	} {
		if got := WhyNot(c.number, c.wrote, c.users); got != c.want {
			t.Errorf("%d %q %v: %s, not %s", c.number, c.wrote, c.users, got, c.want)
		}
	}
}
