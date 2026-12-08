let numbers = [1, 2, 3, 4, 5];
let combined = numbers.concat(6, 7, 8)
console.log(combined)
console.log(combined.join(","))
console.log(numbers.slice(0, 3))
numbers.splice(1, 1, 99)
console.log(numbers)
