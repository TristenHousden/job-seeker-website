from faker import Faker
import json

class Job:
    def __init__(self, name):
        self.name = name

    def to_dict(self):
        return {
            "name": self.name
        }

def encode_to_json(data):
    json_output = []
    for _, item in data.items():
        json_output.append(item.to_dict())

    res = json.dumps(json_output, indent=4)
    with open("output.json", "w") as file:
        file.write(res)

def main():
    num_of_entries = 50;
    data = {}
    fake = Faker()

    # we will use a while loop in order to ensure there are N entries
    while len(data) < num_of_entries:
        data[fake.name()] = Job(fake.name());

    # encode the data into json
    encode_to_json(data)

if __name__ == "__main__":
    main()
