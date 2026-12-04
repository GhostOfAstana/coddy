function processArray(arr) {
  arr.pop()
  arr.push(10)
  if (arr.includes(5)) {
    let replace = arr.indexOf(5)
    arr[replace] = 50
  }
  arr.reverse()
  return arr
}
