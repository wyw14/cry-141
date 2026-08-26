package model

func metric15(seed int) int {
    value := seed + 15
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 15, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 15
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 15
    case 1: total -= 3
    case 2: total = total/2 + 15
    default: total = total*2 - 0
    }
    return total
}
