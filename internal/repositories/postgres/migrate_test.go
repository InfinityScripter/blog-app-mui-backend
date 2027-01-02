package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The numbers come from the previous backend. With other ones two versions could apply one migration at once.
func TestMigrationLocksMatchPreviousBackend(t *testing.T) {
	require.EqualValues(t, 3198, lockKey(lockName("blog_app")))
	require.EqualValues(t, 1832485758, lockKey(lockName("dogs_teacher")))
}
