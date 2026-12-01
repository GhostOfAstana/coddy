let num1 = parseInt(inp[0]); // Не изменяйте эту строку
let num2 = parseInt(inp[1]); // Не изменяйте эту строку
// Введите свой код ниже
const sumRange = (start, end) => {
    let sum = 0
    for (let i = start; i <= end; i++) {
        sum += i
    }
    console.log(`The sum of numbers from ${start} to ${end} is ${sum}.`)
}

sumRange(num1, num2)
