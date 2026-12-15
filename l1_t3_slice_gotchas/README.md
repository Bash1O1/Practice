# Slice gotchas

## 1. What are a slice's length and capacity, and how do they differ?

A slice is a pointer to an underlying array. A slice's length and capacity are different.

- The **length** of the slice is the no. of elements it is initially pointing to.
- The **capacity** of a slice decides the length up to which it can be extended.

For example, if we have an array of size 7 and create a slice `[2:5]`, then the length of the slice will be 3 but the capacity will be 5, because it can be extended to the last element of the array.

## 2. When does `append` write into the original slice's memory, and when does it allocate new memory?

Append writes into the original slice's memory until it reaches the capacity of the slice. New memory (a new array) is allocated when an append crosses the capacity of the slice.

## 3. Why does `b := a` followed by `b[0] = 99` also change `a`?

Because a slice is a pointer to an array, so changing any element in the slice changes the element in the array it is pointing to.

## 4. Show one surprising case you found yourself, where changing one slice unexpectedly changed another. Explain why it happened.

I didn't encounter any such scenario yet, but I can explain a scenario where it can happen. Assume we have:

```go
slice1 := []int{2, 3, 4, 6}
slice2 := slice1[2:4]
slice3 := slice1[3:]
```

If I do a modification in `slice3`, it will change the `slice2` element also.