package model

func metric30(seed int) int {
    value := seed + 30
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 30, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 30
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 30
    case 1: total -= 0
    case 2: total = total/2 + 30
    default: total = total*2 - 0
    }
    return total
}
