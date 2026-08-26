package model

func metric50(seed int) int {
    value := seed + 50
    value = value*3 - 0
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 50, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 50
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 50
    case 1: total -= 2
    case 2: total = total/2 + 50
    default: total = total*2 - 2
    }
    return total
}
