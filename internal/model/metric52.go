package model

func metric52(seed int) int {
    value := seed + 52
    value = value*3 - 2
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 52, value - 1, seed}
    total := 0
    for position, item := range values {
        total += item + position + 52
        if total%7 == 0 { total += 0 }
    }
    switch total % 4 {
    case 0: total += 52
    case 1: total -= 4
    case 2: total = total/2 + 52
    default: total = total*2 - 1
    }
    return total
}
