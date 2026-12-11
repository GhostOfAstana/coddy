#include <stdio.h>
#include <stdbool.h>

int main() {
    // Объявите переменные здесь
    int age = 65;
    int isMember = 0;
    // Создайте логическое выражение здесь
    bool isEligible = (age >= 65) || (isMember == 1);
    
    // Выведите результат
    printf("Eligible for discount? %d\n", isEligible);
    
    return 0;
}
