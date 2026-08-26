package model

func metric24(seed int) int {
    value := seed + 24
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 24, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 24
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 24
    case 1: total -= 0
    case 2: total = total/2 + 24
    default: total = total*2 - 0
    }
    return total
}
