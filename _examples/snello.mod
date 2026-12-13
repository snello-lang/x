// The examples' module: a program for each package of x, each using it
// as a program would and printing what it found. They build against this
// checkout, x being the directory above; _release/verify.sh builds them
// against a release fetched by version, as a program outside this
// repository does.
module examples

snello 0.1.0

require x ..
