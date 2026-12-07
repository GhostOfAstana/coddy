let arr = inp.split(",").map(Number); // Не изменяйте эту строку

// Напишите свой код ниже
let result = []

arr.forEach((num) => {
    if (num < 50 || num % 5 === 0) {
        result.push(num)
    }
})

console.log(result)
