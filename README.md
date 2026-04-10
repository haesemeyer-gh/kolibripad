KolibriPad - One Time Pad Encryption Tool

# 🐦 KolibriPad

- ⚖️ licensed under **[AGPLv3](./LICENSE.md)**
- 🐹 written in **[Go](https://go.dev)**
    - 🔨 deps: [`cobra`](https://github.com/spf13/cobra)
- 🗻 development on **[Codeberg](https://codeberg.org/haesemeyer/kolibripad)**
    - 🔗 [issue tracker](https://codeberg.org/haesemeyer/kolibripad/issues), [kanban](https://codeberg.org/haesemeyer/kolibripad/projects)

## About

This is a simple and easy to understand implementation of the **One Time Pad**,
a symmetrical algorithm for text encryption that you can also calculate by hand.

I wanted a tool to let me easily use this algorithm with any custom character set,
a tool I could easily modify and that I know every line of source code of.

## Usage

*Run `kolibripad --help` or `kolibripad [subcommand] --help` for information on how to use the commands.*

KolibriPad can be used for both encryption and decryption with the respective subcommands.

### Keys

The default version of KolibriPad will use a german standard typewriters keyboard with **88 keys**.
Here is an overview:
```
1 2 3 4 5 6 7 8 9 + ß ´
q w e r t z u i o p ü
a s d f g h j k l ö ä
y x c v b n m , . -

; " = % & ( ) _ § / : `
Q W E R T Z U I O P Ü
A S D F G H J K L Ö Ä
Y X C V B N M ? ! '
```

### Character Replacement

Since this is supposed to work with a typewriter and entirely visible text,
this tool expects you to replace some characters when typing out a message and will also automatically replace some of them.
Here is a List:

- **`Carriage Return / New Line` → [`´`]**
*A New Line has weird behavior, so a standalone `´` should be used instead.*

- **[`SPACE`] → [`_`]**
*There is no reason for a standalone underscore and a single space is invisible, so a standalone `_` will be used to represent a space.*

- **[`0`] → [`O`]**
*You might have noticed that there is no 0 key on the typewriter. Any `0` as input will be converted to an `O`.*

- **`OTHER` → `\``**
*Since there are only 88 available characters, any other ones will have to be replaced with a standalone `\``.*

The Information for 0→O and *other* characters will be lost,
but when typing a decrypted message back out, you can replace the visual indicators `´` and `_` with the proper keys again.

- - -

## Algorithm

Any character will be converted to a number.
For example:
```
A = 1
B = 2
C = 3
```

We have both a **key** and **plain text message** we want to encrypt:
```
Text:   ABCW
Key:    DEFG
```

For each character, we will now encrypt by calculating:

> ( [plain text character] + [keys character] ) % [amount of all possible characters]

Let's say we have 26 letters. (**`N=26`**) We would calculate:
```
A+D =  1+4 =  5
B+E =  2+5 =  7
C+F =  3+6 =  9
W+G = 23+7 = 30
```

...but unfortunately, we don't have a 30th character to represent the final encrypted letter,
so we also have to calculate every number **modulo `N`**. (remainder after division)
```
 5 % 26 = 5
 7 % 26 = 7
 9 % 26 = 9
30 % 26 = 4
```

The final character can then be represented with characters again.
This encrypted message would be: ***`EGID`***.
This message, if you use a truly random key, can **never** be decrypted again,
unless you know the key that was used to create it.

If you know the key, you can simply subtract the key again:
```
(E=5) - (D=4) =  1
(G=7) - (E=5) =  2
(I=9) - (F=6) =  3
(D=4) - (G=7) = -3
```

...remember the modulo operation, we don't have a -3th key:
```
 1 % 26 =  1 = A
 2 % 26 =  2 = B
 3 % 26 =  3 = C
-3 % 26 = 23 = W
```

As you can see, anyone with the key can decrypt and read the message.
(As well as send an encrypted message to you!)

