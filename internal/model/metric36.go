package model

func metric36(seed int) int {
    value := seed + 36
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 36, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 36
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 36
    case 1: total -= 0
    case 2: total = total/2 + 36
    default: total = total*2 - 0
    }
    return total
}
