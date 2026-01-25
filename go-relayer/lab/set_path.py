import yaml
import sys


def update_yaml_paths(yaml1_path, yaml2_path, output_path=None):
    # Load YAML files
    with open(yaml1_path, "r") as file1, open(yaml2_path, "r") as file2:
        yaml1 = yaml.safe_load(file1)
        yaml2 = yaml.safe_load(file2)

    # Update paths in yaml1 with paths from yaml2
    if "paths" in yaml2:
        yaml1["paths"] = yaml2["paths"]
    else:
        print("Warning: 'paths' attribute not found in yaml2. No changes made.")

    # Save the updated YAML
    output_path = (
        output_path or yaml1_path
    )  # Overwrite yaml1 if no output path is provided
    with open(output_path, "w") as file:
        yaml.dump(yaml1, file, sort_keys=False)

    print(f"Updated YAML saved to {output_path}")


if __name__ == "__main__":
    # Check for correct number of arguments
    if len(sys.argv) < 3:
        print("Usage: python set_path.py <yaml1_path> <yaml2_path> [output_path]")
        sys.exit(1)

    # Parse command-line arguments
    yaml1_path = sys.argv[1]
    yaml2_path = sys.argv[2]
    output_path = sys.argv[3] if len(sys.argv) > 3 else None

    # Call the function
    update_yaml_paths(yaml1_path, yaml2_path, output_path)
