package main

import (
	"fmt"

	"github.com/emirpasic/gods/v2/queues/priorityqueue"
)

type state struct {
	board     [3][3]int
	row       int
	col       int
	cost      int
	huaristic int
}

func main() {
	puzzle := [3][3]int{
		{5, 6, 7},
		{4, 0, 8},
		{3, 1, 2}, // swapped 1 and 2 here
	}
	solveEightPuzzle(puzzle)
}

func solveEightPuzzle(puzzle [3][3]int) {
	pq := priorityqueue.NewWith[state](func(x, y state) int {
		xTotal := x.cost + x.huaristic
		yTotal := y.cost + y.huaristic
		return xTotal - yTotal
	})
	rowLen := len(puzzle)
	colLen := len(puzzle[0])

	row := 0
	col := 0
	for i := range puzzle {
		for j := range puzzle[0] {
			if puzzle[i][j] == 0 {
				row = i
				col = j
				goto end
			}
		}
	}
end:

	goal := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 0},
	}

	initalHuaristic := 0
	for i := range puzzle {
		for j := range puzzle[0] {
			tileRow := (puzzle[i][j] - 1) / 3
			tileCol := (puzzle[i][j] - 1) % 3
			if puzzle[i][j] == 0 {
				tileRow, tileCol = 2, 2
			}
			inc := abs(tileRow-i) + abs(tileCol-j)
			initalHuaristic = initalHuaristic + inc
		}
	}

	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	pq.Enqueue(state{
		board:     puzzle,
		row:       row,
		col:       col,
		cost:      0,
		huaristic: initalHuaristic,
	})

	prevMap := make(map[[3][3]int][3][3]int)
	visited := make(map[[3][3]int]bool)

	found := false
	for !pq.Empty() {
		_state, _ := pq.Peek()
		board, row, col, cost, huaristic := _state.board, _state.row, _state.col, _state.cost, _state.huaristic
		visited[board] = true
		if board == goal {
			found = true
			break
		}
		pq.Dequeue()

		for _, dir := range directions {
			newRow := row + dir[0]
			newCol := col + dir[1]

			if newRow < 0 || newRow >= rowLen || newCol < 0 || newCol >= colLen {
				continue
			}

			newBoard := board
			newBoard[row][col], newBoard[newRow][newCol] = newBoard[newRow][newCol], newBoard[row][col]
			if visited[newBoard] {
				continue
			}
			prevMap[newBoard] = board

			newCost := cost + 1
			swappedCorrectRow := (newBoard[row][col] - 1) / 3
			swappedCorrectCol := (newBoard[row][col] - 1) % 3
			oldSwappedManDis := abs(swappedCorrectRow-newRow) + abs(swappedCorrectCol-newCol)
			newSwappedManDis := abs(swappedCorrectRow-col) + abs(swappedCorrectCol-col)
			oldZeroManDis := abs(2-row) + abs(2-col)
			newZeroManDis := abs(2-newRow) + abs(2-newCol)
			newHuaristic := huaristic - oldSwappedManDis - oldZeroManDis + newSwappedManDis + newZeroManDis

			pq.Enqueue(state{
				board:     newBoard,
				row:       newRow,
				col:       newCol,
				cost:      newCost,
				huaristic: newHuaristic,
			})
		}
	}

	result := [][3][3]int{}

	if !found {
		return
	}

	ptr := goal
	for ptr != puzzle {
		result = append(result, ptr)
		ptr = prevMap[ptr]
	}

	result = append(result, ptr)

	for i := len(result) - 1; i >= 0; i-- {
		for _, line := range result[i] {
			fmt.Println(line)
		}
		fmt.Println()
	}

}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}
