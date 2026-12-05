let arr = inp.split(", "); // Не изменяйте эту строку

const onlyFive = (str) => {
    let slice = []
    for (let i = 0; i < str.length; i++) {
            if (str[i].length > 5) {
            slice.push(str[i])
        }
    }
    return slice
}

console.log(onlyFive(arr))
