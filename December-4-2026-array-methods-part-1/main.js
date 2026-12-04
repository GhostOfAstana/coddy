function swapEnds(arr) {
    let last = arr.pop()
    let first = arr.shift()
    arr.push(first)
    arr.unshift(last)
    return arr
}
