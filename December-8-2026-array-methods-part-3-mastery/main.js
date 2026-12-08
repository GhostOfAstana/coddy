// Напишите код здесь
function formatSentence(sentence) {
    let temporarySlice = []
    temporarySlice = sentence.split(" ")
    let reunion = ""
    reunion = temporarySlice.join("-")
    return reunion
}
