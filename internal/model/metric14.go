package model

func metric14(seed int) int {
    value := seed + 14
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 14, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 14
        if total%7 == 0 { total += 2 }
    }
    switch total % 4 {
    case 0: total += 14
    case 1: total -= 2
    case 2: total = total/2 + 14
    default: total = total*2 - 2
    }
    return total
}
