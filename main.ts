/**
 * @author Daren Ileleji
 * @versopn 1.0.0
 * @date 2025-11-20
 * @fileoverview This program will ask for the amount of cents you have, then convert it into dollars
 */

// Variables
let TotalCents: number = 0;
let Cents: number = 0;
let CentsString: string = "";
let Dollars: number = 0;

// Input
CentsString = prompt("Input the cents please:") || "invalid amount";

// Process
TotalCents = parseInt(CentsString);
Dollars = TotalCents / 100
Cents = TotalCents % 100

// Output
console.log(`That is ${Dollars} dollars and ${Cents} cents.`);

console.log("\nDone.")
