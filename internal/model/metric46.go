package model

func metric46(seed int) int {
    value := seed + 46
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 46, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 46
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 46
    case 1: total -= 4
    case 2: total = total/2 + 46
    default: total = total*2 - 1
    }
    return total
}
