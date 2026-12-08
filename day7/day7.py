from z3 import Real, Solver, sat

import re

nodeMap = {}

absolute_pattern = r"([A-Z]+) is at (\d+),(\d+)"
relative_pattern = r"([A-Z]+) is ([-+]\d+),([-+]\d+) from ([A-Z]+)"
between_pattern = r"([A-Z]+) is between ([A-Z]+) and ([A-Z]+)"

s = Solver()

def register_node(node_name):
    nodeMap.setdefault(node_name, {})

    x_name = f"{node_name}x"
    x_var = Real(x_name)

    y_name = f"{node_name}y"
    y_var = Real(y_name)

    nodeMap[node_name]["x"] = x_var
    nodeMap[node_name]["y"] = y_var

def x(node_name):
    return nodeMap[node_name]["x"]

def y(node_name):
    return nodeMap[node_name]["y"]

with open("input", "r", encoding="utf-8") as file:
    for line in file:

        if "at" in line:
            print(line.strip())
            match = re.match(absolute_pattern, line)
            if match:
                node_name = match.group(1)
                x_val = match.group(2)
                y_val = match.group(3)

                register_node(node_name)

                s.add(x(node_name) == x_val)
                s.add(y(node_name) == y_val)
        elif "between" in line:
            print(line.strip())
            match = re.match(between_pattern, line)
            if match:
                node_name = match.group(1)
                node_one = match.group(2)
                node_two = match.group(3)

                register_node(node_name)
                register_node(node_one)
                register_node(node_two)

                s.add((x(node_one) + x(node_two)) / 2.0 == x(node_name))
                s.add((y(node_one) + y(node_two)) / 2.0 == y(node_name))
        else:
            print(line.strip())
            match = re.match(relative_pattern, line)
            if match:
                node_name = match.group(1)
                x_shift = match.group(2)
                y_shift = match.group(3)
                comparison_node = match.group(4)

                register_node(node_name)
                register_node(comparison_node)

                x_int = int(x_shift)
                y_int = int(y_shift)

                print(f"we read {x_shift} as {x_int}")
                print(f"we read {y_shift} as {y_int}")

                s.add(x(comparison_node) + x_int == x(node_name))
                s.add(y(comparison_node) + y_int == y(node_name))

print(s.assertions())
print(s.units())
print(s.non_units())

if s.check() == sat:
    print("Solution found:", s.model())

    xx = Real("SHOVELx")
    xy = Real("SHOVELy")
    x_val = s.model().eval(xx)
    y_val = s.model().eval(xy)
    print("SHOVEL is at:", x_val, y_val)

    xx = Real("Xx")
    xy = Real("Xy")
    x_val = s.model().eval(xx)
    y_val = s.model().eval(xy)
    print("X is at:", x_val, y_val)
else:
    print("No solution exists.")
