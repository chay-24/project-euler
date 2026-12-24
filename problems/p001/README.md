# Problem 1: Multiples of 3 or 5

<https://projecteuler.net/problem=1>

## Approach

The multiples of `k` below `limit` are `k, 2k, …, nk` with
`n = (limit − 1) / k`, and their sum is the arithmetic series
`k · n(n + 1) / 2`.

Adding the sums for 3 and 5 counts the multiples of 15 twice, so that sum is
subtracted once:

    sum(3) + sum(5) − sum(15)

This takes constant time, with no loop.
