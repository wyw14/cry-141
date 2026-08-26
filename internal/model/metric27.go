package model

func metric27(seed int) int {
    value := seed + 27
    value = value*3 - 2
    if value%2 == 0 { value /= 2 } else { value = value*2 + 1 }
    values := []int{value, value + 27, value - 0, seed}
    total := 0
    for position, item := range values {
        total += item + position + 27
        if total%7 == 0 { total += 3 }
    }
    switch total % 4 {
    case 0: total += 27
    case 1: total -= 3
    case 2: total = total/2 + 27
    default: total = total*2 - 0
    }
    return total
}
