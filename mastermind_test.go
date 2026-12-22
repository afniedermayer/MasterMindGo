package main

import "testing"

func BenchmarkCompare(b *testing.B) {
	g1, g2 := RandomGuess(), RandomGuess()
	for i := 0; i < b.N; i++ {
		_ = Compare(g1, g2)
	}
}

func BenchmarkFL(b *testing.B) {
	answer := Compare(RandomGuess(), RandomGuess())
	fl := FrequencyList{}
	for i := 0; i < b.N; i++ {
		fl.Incr(answer)
	}
}


func TestFrequencyListIncr(t *testing.T) {
	fl := FrequencyList{}
	answer := Answer{blacks: 1, whites: 2}
	fl.Incr(answer)
	fl.Incr(answer)
	if got := fl[Index(answer)]; got != 2 {
		t.Errorf("count after two calls of Incr = %d, want 2", got)
	}
}

// With entropy maximization, no combination needs more than 6 guesses.
// Choosing any guess that is still possible needs up to 9.
func TestNumberOfGuesses(t *testing.T) {
	for _, solution := range []Guess{
		{Red, White, Green, Empty},
		{Empty, Empty, Empty, Empty},
		{Yellow, Yellow, Green, Green},
		{White, Green, White, Green},
	} {
		steps := 0
		Play(func(guess Guess) (Answer, bool) {
			steps++
			return Compare(guess, solution), false
		})
		if steps > 6 {
			t.Errorf("%v needed %d guesses, want at most 6", solution, steps)
		}
	}
}
