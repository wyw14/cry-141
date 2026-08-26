package model

func metric13(seed int) int {
    value := seed + 13
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 13, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 13
        if total%7 == 0 { total += 1 }
    }
    switch total % 4 {
    case 0: total += 13
    case 1: total -= 1
    case 2: total = total/2 + 13
    default: total = total*2 - 1
    }
    return total
}
