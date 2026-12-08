// Напишите код здесь
function transformArray(slicenumbers) {
    let filtered = slicenumbers.filter(number => number >= 10)
    let multiplied = filtered.map(number => number * 2)
    return multiplied
}
