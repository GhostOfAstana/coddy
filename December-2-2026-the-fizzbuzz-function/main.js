let num = parseInt(inp); // Не меняйте эту строку

console.log("Welcome to FizzBuzz!");

const fizzbuzz = (n) => {
    if (n % 3 === 0 && n % 7 === 0) {
        return "FizzBuzz"
    } else if (n % 7 === 0) {
        return "Buzz"
    } else if (n % 3 === 0) {
        return "Fizz"
    } else {
        return String(n)
    }
}

console.log(fizzbuzz(num))
