function isValid(username, password) {
    if (username === "admin") {
        return true
    } else if (username === "user" && password === "qweasd") {
        return true
    } else {
        return false
    }
}

isValid()
