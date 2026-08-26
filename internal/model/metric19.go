package model

func metric19(seed int) int {
    value := seed + 19
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 19, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 19
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 19
    case 1: total -= 1
    case 2: total = total/2 + 19
    default: total = total*2 - 1
    }
    return total
}
