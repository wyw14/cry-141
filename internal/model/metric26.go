package model

func metric26(seed int) int {
    value := seed + 26
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 26, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 26
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 26
    case 1: total -= 2
    case 2: total = total/2 + 26
    default: total = total*2 - 2
    }
    return total
}
