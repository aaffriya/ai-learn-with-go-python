class Store:
    def __init__(self, dim: int):
        self.dim = dim
        self.data = []

    def add(self, vec):
        if len(vec) != self.dim:
            raise ValueError("dimension mismatch")
        self.data.extend(vec)

    def get(self, idx: int) -> list[float]:
        start = idx * self.dim
        end = start + self.dim
        return self.data[start:end]


def main():
    store = Store(3)

    store.add([1, 2, 3])
    store.add([4, 5, 6])
    store.add([7, 8, 9])

    print(store.get(0))
    print(store.get(1))
    print(store.get(2))


if __name__ == "__main__":
    main()
