package stack_test

import (
	"testing"

	"github.com/mga135/stack"
	"github.com/stretchr/testify/require"
)

func TestStack(t *testing.T) {
	t.Parallel()

	s := stack.New[int]()
	require.Nil(t, s.Top())
	require.Nil(t, s.Pop())
	require.Equal(t, 0, s.Len())
	require.Equal(t, "nil", s.String())

	s.Push(1)

	v := s.Top()
	require.NotNil(t, v)
	require.Equal(t, 1, *v)
	require.Equal(t, 1, s.Len())
	require.Equal(t, "1 -> nil", s.String())

	v = s.Pop()
	require.NotNil(t, v)
	require.Equal(t, 1, *v)
	require.Equal(t, 0, s.Len())

	s.Push(1)
	s.Push(2)

	v = s.Top()
	require.NotNil(t, v)
	require.Equal(t, 2, *v)
	require.Equal(t, 2, s.Len())
	require.Equal(t, "2 -> 1 -> nil", s.String())

	v = s.Pop()
	require.NotNil(t, v)
	require.Equal(t, 2, *v)
	require.Equal(t, 1, s.Len())

	v = s.Pop()
	require.NotNil(t, v)
	require.Equal(t, 1, *v)
	require.Equal(t, 0, s.Len())
}
