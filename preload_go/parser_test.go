package preload_go

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func pirComparator(a ProcessInfoResult, b ProcessInfoResult) bool {
	// take care of the easy stuff
	if !reflect.DeepEqual(a.Args, b.Args) || a.FileName != b.FileName || a.Found != b.Found {
		return false
	}
	// compare env (add all to set, then remove all from set)
	am := map[string]string{}
	for _, v := range a.EnvsToUpdate {
		am[v.Key] = v.Value
	}
	bm := map[string]string{}
	for _, v := range b.EnvsToUpdate {
		bm[v.Key] = v.Value
	}
	return reflect.DeepEqual(am, bm)
}

func TestProcessInfo_FileReader(t *testing.T) {
	data := []struct {
		name string
		pi   ProcessInfo
		ok   bool
	}{
		{
			name: "basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/match:./testdata/dev"},
			},
			ok: true,
		},
		{
			name: "swap_path_basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: true,
		},
		{
			name: "not_present",
			pi: ProcessInfo{
				FileName: "not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
		{
			name: "not_present_absolute",
			pi: ProcessInfo{
				FileName: "/not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			f, ok := d.pi.FileReader()
			if ok != d.ok {
				t.Errorf("expected %v, got %v", d.ok, ok)
			}
			if f != nil {
				f.Close()
			}
		})
	}
}

func TestLibCParsing(t *testing.T) {
	libc := LibC("glibc:2.32")
	assert.True(t, libc.IsGlibc())
	assert.False(t, libc.IsMusl())
	assert.Equal(t, "2.32", libc.Version())
	assert.True(t, libc.AtLeastVersion("1"))
	assert.True(t, libc.AtLeastVersion("2"))
	assert.True(t, libc.AtLeastVersion("2.31"))
	assert.True(t, libc.AtLeastVersion("2.32"))
	assert.False(t, libc.AtLeastVersion("2.33"))
	assert.False(t, libc.AtLeastVersion("3.0"))

	libc = LibC("musl")
	assert.False(t, libc.IsGlibc())
	assert.True(t, libc.IsMusl())
	assert.Equal(t, "", libc.Version())
	assert.False(t, libc.AtLeastVersion("1"))

	badLibC := LibC("glibc:2.32:extra")
	assert.False(t, badLibC.AtLeastVersion("2.32"))
	assert.False(t, badLibC.AtLeastVersion("1.0.0"))
	badLibC = LibC("glibc:2.32:2.33")
	assert.False(t, badLibC.AtLeastVersion("2.32"))
	assert.False(t, badLibC.AtLeastVersion("1.0.0"))
}
