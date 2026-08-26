package model

func metric12(seed int) int {
    value := seed + 12
    value = value*3 - 2
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 12, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 12
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 12
    case 1: total -= 0
    case 2: total = total/2 + 12
    default: total = total*2 - 0
    }
    return total
}
