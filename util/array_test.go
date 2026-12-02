package util

import "testing"

func TestContain(t *testing.T) {
	if ok, err := Contain("a", []string{"a", "b"}); !ok || err != nil {
		t.Fatalf("string in slice = (%v, %v), want true,nil", ok, err)
	}
	if ok, err := Contain(2, []int{1, 2, 3}); !ok || err != nil {
		t.Fatalf("int in slice = (%v, %v), want true,nil", ok, err)
	}
	if ok, err := Contain("x", []string{"a", "b"}); ok || err == nil {
		t.Fatalf("string not in slice = (%v, %v), want false,err", ok, err)
	}
	if ok, err := Contain(1, nil); ok || err == nil {
		t.Fatalf("nil slice = (%v, %v), want false,err", ok, err)
	}
}

func TestURIContain(t *testing.T) {
    tests := []struct{
        name string
        path string
        list []string
        want bool
    }{
        {"contains segment", "/api/noauth/login", []string{"noauth","static"}, true},
        {"not contained", "/api/auth/login", []string{"noauth","static"}, false},
        {"empty list", "/any/path", []string{}, false},
        {"substring mid", "/assets/static/js/app.js", []string{"static/js"}, true},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got, err := URIContain(tc.path, tc.list)
            if tc.want {
                if !got || err != nil {
                    t.Fatalf("URIContain(%q, %v) = (%v, %v), want true,nil", tc.path, tc.list, got, err)
                }
            } else {
                if got || err == nil {
                    t.Fatalf("URIContain(%q, %v) = (%v, %v), want false,err", tc.path, tc.list, got, err)
                }
            }
        })
    }
}
