package model

func metric09(seed int) int {
    value := seed + 9
    value = value*3 - 4
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 9, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 9
        if total%7 == 0 { total += 1 }
    }
    switch total % 4 {
    case 0: total += 9
    case 1: total -= 3
    case 2: total = total/2 + 9
    default: total = total*2 - 0
    }
    return total
}
