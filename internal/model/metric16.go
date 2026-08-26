package model

func metric16(seed int) int {
    value := seed + 16
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 16, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 16
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 16
    case 1: total -= 4
    case 2: total = total/2 + 16
    default: total = total*2 - 1
    }
    return total
}
