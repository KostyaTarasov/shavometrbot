package domain

import "fmt"

const (
	MinScore Score = 10
	MaxScore Score = 50
)

type Score int16

func (s Score) String() string { return fmt.Sprintf("%d.%d", s/10, s%10) }
