package visitors

// Pipe1 applies a single function to an initial value
func Pipe1[TInitial any, R1 any](init TInitial, fn1 func(TInitial) R1) R1 {
	return fn1(init)
}

// Pipe2 applies two functions in sequence to an initial value
func Pipe2[TInitial any, R1 any, R2 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2) R2 {
	return fn2(fn1(init))
}

// Pipe3 applies three functions in sequence to an initial value
func Pipe3[TInitial any, R1 any, R2 any, R3 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3) R3 {
	return fn3(fn2(fn1(init)))
}

// Pipe4 applies four functions in sequence to an initial value
func Pipe4[TInitial any, R1 any, R2 any, R3 any, R4 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4) R4 {
	return fn4(fn3(fn2(fn1(init))))
}

// Pipe5 applies five functions in sequence to an initial value
func Pipe5[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5) R5 {
	return fn5(fn4(fn3(fn2(fn1(init)))))
}

// Pipe6 applies six functions in sequence to an initial value
func Pipe6[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any, R6 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5, fn6 func(R5) R6) R6 {
	return fn6(fn5(fn4(fn3(fn2(fn1(init))))))
}

// Pipe7 applies seven functions in sequence to an initial value
func Pipe7[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any, R6 any, R7 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5, fn6 func(R5) R6, fn7 func(R6) R7) R7 {
	return fn7(fn6(fn5(fn4(fn3(fn2(fn1(init)))))))
}

// Pipe8 applies eight functions in sequence to an initial value
func Pipe8[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any, R6 any, R7 any, R8 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5, fn6 func(R5) R6, fn7 func(R6) R7, fn8 func(R7) R8) R8 {
	return fn8(fn7(fn6(fn5(fn4(fn3(fn2(fn1(init))))))))
}

// Pipe9 applies nine functions in sequence to an initial value
func Pipe9[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any, R6 any, R7 any, R8 any, R9 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5, fn6 func(R5) R6, fn7 func(R6) R7, fn8 func(R7) R8, fn9 func(R8) R9) R9 {
	return fn9(fn8(fn7(fn6(fn5(fn4(fn3(fn2(fn1(init)))))))))
}

// Pipe10 applies ten functions in sequence to an initial value
func Pipe10[TInitial any, R1 any, R2 any, R3 any, R4 any, R5 any, R6 any, R7 any, R8 any, R9 any, R10 any](init TInitial, fn1 func(TInitial) R1, fn2 func(R1) R2, fn3 func(R2) R3, fn4 func(R3) R4, fn5 func(R4) R5, fn6 func(R5) R6, fn7 func(R6) R7, fn8 func(R7) R8, fn9 func(R8) R9, fn10 func(R9) R10) R10 {
	return fn10(fn9(fn8(fn7(fn6(fn5(fn4(fn3(fn2(fn1(init))))))))))
}