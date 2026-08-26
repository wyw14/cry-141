package model

func metric42(seed int) int {
    value := seed + 42
    value = value*3 - 2
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 42, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 42
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 42
    case 1: total -= 0
    case 2: total = total/2 + 42
    default: total = total*2 - 0
    }
    return total
}
