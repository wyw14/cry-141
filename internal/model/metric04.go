package model

func metric04(seed int) int {
    value := seed + 4
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 4, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 4
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 4
    case 1: total -= 4
    case 2: total = total/2 + 4
    default: total = total*2 - 1
    }
    return total
}
