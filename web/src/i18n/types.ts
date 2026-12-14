// Types that read the arguments a message takes out of its literal text, so a
// call that forgets one, or passes one the message does not have, fails tsc.

type Tail<
  S extends string,
  D extends unknown[],
> = S extends `${infer C}${infer T}`
  ? C extends "{"
    ? Tail<T, [...D, 0]>
    : C extends "}"
      ? D extends [unknown, ...infer P]
        ? P["length"] extends 0
          ? T
          : Tail<T, P>
        : T
      : Tail<T, D>
  : "";

type Close<S extends string> = S extends `${infer H}}${string}` ? H : never;
type Ident<S extends string> = S extends `${infer H},${string}`
  ? H extends `${string}}${string}`
    ? Close<S>
    : H
  : Close<S>;

type Trim<S extends string> = S extends ` ${infer R}`
  ? Trim<R>
  : S extends `${infer R} `
    ? Trim<R>
    : S;

/** The argument names of a message text: "{n, plural, one {# file} other {# files}} in {dir}" is "n" | "dir". */
export type ArgNames<S extends string> = S extends `${string}{${infer R}`
  ? Trim<Ident<R>> | ArgNames<Tail<R, [0]>>
  : never;

/** The second argument of t(): required exactly when the message has arguments. */
export type ArgsOf<S extends string> = [ArgNames<S>] extends [never]
  ? []
  : [params: { [K in ArgNames<S>]: string | number }];
