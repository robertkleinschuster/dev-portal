#import "PTCache.h"

// one file: {"at": seconds since 1970, "body": the answer as text} - the answer's bytes stay as sent
static NSString *const kCatalog = @"catalog.json", *const kProfile = @"profile.json", *const kKnown = @"known.json";

@implementation PTCache {
    NSURL *_dir;
}

+ (instancetype)shared {
    static PTCache *c;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        NSURL *support = [[NSFileManager.defaultManager URLsForDirectory:NSApplicationSupportDirectory inDomains:NSUserDomainMask] firstObject];
        c = [[self alloc] initWithDirectory:[support URLByAppendingPathComponent:@"Portal" isDirectory:YES]];
    });
    return c;
}

- (instancetype)initWithDirectory:(NSURL *)dir {
    if ((self = [super init])) {
        _dir = dir;
        [NSFileManager.defaultManager createDirectoryAtURL:dir withIntermediateDirectories:YES attributes:nil error:nil];
        [dir setResourceValue:@YES forKey:NSURLIsExcludedFromBackupKey error:nil];   // it is all fetched again
    }
    return self;
}

- (void)write:(id)object to:(NSString *)name {
    NSData *d = [NSJSONSerialization dataWithJSONObject:object options:0 error:nil];
    if (!d || ![d writeToURL:[_dir URLByAppendingPathComponent:name] atomically:YES])
        NSLog(@"portal: cache: could not write %@", name);
}

- (NSDictionary *)read:(NSString *)name {
    NSData *d = [NSData dataWithContentsOfURL:[_dir URLByAppendingPathComponent:name]];
    id o = d ? [NSJSONSerialization JSONObjectWithData:d options:0 error:nil] : nil;
    return [o isKindOfClass:[NSDictionary class]] ? o : nil;
}

- (void)keep:(NSData *)body at:(NSDate *)at name:(NSString *)name {
    NSString *text = [[NSString alloc] initWithData:body encoding:NSUTF8StringEncoding];
    if (text) [self write:@{@"at": @(at.timeIntervalSince1970), @"body": text} to:name];
}

- (id)bodyOf:(NSString *)name at:(NSDate **)at {
    NSDictionary *f = [self read:name];
    NSString *text = [f[@"body"] isKindOfClass:[NSString class]] ? f[@"body"] : nil;
    if (at) *at = [f[@"at"] isKindOfClass:[NSNumber class]] ? [NSDate dateWithTimeIntervalSince1970:[f[@"at"] doubleValue]] : nil;
    NSData *d = [text dataUsingEncoding:NSUTF8StringEncoding];
    return d ? [NSJSONSerialization JSONObjectWithData:d options:0 error:nil] : nil;
}

- (void)keepCatalog:(NSData *)body at:(NSDate *)at { [self keep:body at:at name:kCatalog]; }

- (PTCatalog *)catalog { return [PTCatalog catalogWithJSON:[self bodyOf:kCatalog at:NULL]]; }

- (NSDate *)catalogAt {
    NSDate *at;
    [self bodyOf:kCatalog at:&at];
    return at;
}

- (void)keepProfile:(NSData *)body at:(NSDate *)at { [self keep:body at:at name:kProfile]; }

- (PTProfile *)profile { return [PTProfile profileWithJSON:[self bodyOf:kProfile at:NULL]]; }

- (NSDictionary *)known {
    NSDictionary *k = [self read:kKnown][@"builds"];
    return [k isKindOfClass:[NSDictionary class]] ? k : nil;
}

- (void)setKnown:(NSDictionary *)known {
    [self write:@{@"builds": known ?: @{}} to:kKnown];
}

@end
