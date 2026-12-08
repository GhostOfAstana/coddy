function transformArray(slicenumbers) {
    return slicenumbers.filter(number => number >= 10).map(number => number * 2)
}
