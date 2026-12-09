let arr1 = inp[0].split(", ").map(Number);
let arr2 = inp[1].split(", ").map(Number);
// Напишите свой код ниже
function presentOf(array1, array2) {
    let arr3 = []
    for (let present of array1) {
        if (array2.indexOf(present) === -1) {
            arr3.push(present)
        }
    }
    return arr3
}

console.log(presentOf(arr1, arr2))
