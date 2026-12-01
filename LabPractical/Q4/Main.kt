data class Student(val name: String, val percentage: Double)

fun main() {
    val students = listOf(
        Student("Asha", 82.5),
        Student("Ravi", 36.0),
        Student("Skibidi", 67.0),
    )

    val passedNames = students.filter { it.percentage >= 40 }.map { it.name }
    println("Passed students: $passedNames")

    val sortedNames = students.sortedByDescending { it.percentage }.map { it.name }
    println("Sorted by percentage (descending): $sortedNames")

    val averagePercentage = students.map { it.percentage }.average()
    println("Average percentage: $averagePercentage")

    val grouped = students.groupBy { if (it.percentage >= 40) "Pass" else "Fail" }
    val passCount = grouped["Pass"]?.size ?: 0
    val failCount = grouped["Fail"]?.size ?: 0
    println("Pass count: $passCount")
    println("Fail count: $failCount")
}
