package model

func metric23(seed int) int {
    value := seed + 23
    value = value*3 - 3
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 23, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 23
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 23
    case 1: total -= 5
    case 2: total = total/2 + 23
    default: total = total*2 - 2
    }
    return total
}
