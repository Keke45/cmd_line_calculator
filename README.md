 
**Go CLI Calculator**

An interactive menu based command-line calculator written in Go. This application provides a straightforward terminal interface for performing basic arithmetic operations with built-in input validation and safety checks.  
I built this project as a hands-on way to learn the fundamentals of the Go programming language!



 **Features**

- _Interactive Menu_:  Clean terminal-based user interface to select operations.  
- _Core Arithmetic_:  Supports Addition, Subtraction, Multiplication, and Division.  
- _Robust Error Handling_:  Prevents application crashes from invalid or non-numeric inputs.  Also explicitly handles and prevents division-by-zero errors.  
- _Continuous Execution_:  Runs in a continuous loop so you can perform multiple calculations without restarting the application


 
 **Lessons Learnt**

Building this calculator helped me get familiar with Go's unique, explicit way of doing things. Here are the key Go concepts I mastered:

- _Idiomatic Error Handling_:  I learned how Go handles errors as first-class values. I implemented explicit checks (if err != nil) to catch bad user inputs and prevent the program from crashing.  
- _Multiple Return Values_:  I learned that Go functions can return more than one value. For example, my functions return both the calculated result and an error status.  
- _Console I/O with fmt_:  I gained experience using the fmt package to capture user inputs, and understanding formatting verbs.  
- _Control Flow & Infinite Loops_:  I used an infinite for loop combined with break and continue statements to keep the CLI application running seamlessly until the user explicitly decides to exit.  
- _Strict Type Safety_:  Working with int for menu choices and float64 for mathematical calculations reinforced how Go enforces strict type safety at compile time



 **Getting Started**

Prerequisites

To run this project locally, you need to have Go installed on your machine. You can download it from the official Go website.



 **How It Works**

When you launch the application, you will be prompted with a menu:  

=======CALCULATOR!=======

Choose an operation!
1. Addition
2. Subtraction
3. Multiplication
4. Division
5. Exit
Enter your choice: 

_Simply type the number corresponding to your choice, hit Enter, and follow the prompts to input your numbers._
