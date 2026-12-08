let arr = inp.split(", ").map(Number);
// Напишите свой код ниже
function sliceNumber(numbers) {
    let half = Math.floor(numbers.length / 2)
    if (numbers.length % 2 === 0) {
        console.log(numbers.slice(half - 1, half + 1))
    } else {
        console.log(numbers.slice(half - 1, half + 2))
    }
}

sliceNumber(arr)
