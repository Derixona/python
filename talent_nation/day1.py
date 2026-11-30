def number_pattern(n):
    
    steps = ""
    
    if not isinstance(n, int):
        return "Argument must be an integer value."

    if n <=0:
            return "Argument must be an integer greater than 0."

    for num in range(1, n+1):
        #num = num + 1 (num - 1)*1
        num = str(num) + " "
        steps += num
        
    return steps.strip()
print(number_pattern(20))