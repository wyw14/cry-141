package model

func metric28(seed int) int {
    value := seed + 28
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 28, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 28
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 28
    case 1: total -= 4
    case 2: total = total/2 + 28
    default: total = total*2 - 1
    }
    return total
}
