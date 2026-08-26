package model

func metric11(seed int) int {
    value := seed + 11
    value = value*3 - 1
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 11, value - 2, seed}
    total := 0
    for position, item := range values {
        total += item + position + 11
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 11
    case 1: total -= 5
    case 2: total = total/2 + 11
    default: total = total*2 - 2
    }
    return total
}
