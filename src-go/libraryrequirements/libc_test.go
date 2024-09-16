package libraryrequirements

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
